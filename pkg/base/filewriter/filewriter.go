package filewriter

import (
	"bytes"
	"container/list"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
)

// FileWriter
type FileWriter struct {
	// 配置
	opt option

	// 文件目录
	dir string
	// 文件名
	name string
	// 当前文件分割时间格式
	curRotateFormat string
	// 当前文件分割编号
	curSplitNum int

	// 当前分割文件
	currentFile *File
	// 当前目录下的分割文件信息列表
	rotateFileList *list.List
	// 日志logger
	logger *log.Logger

	// 用于表示文件是否关闭写入的标志符
	closed int32
	// 用于同时文件关闭
	notifyClose chan bool

	// 管道缓冲区
	writeBuf chan *bytes.Buffer
	// buffer对象池
	bufPool *sync.Pool
	// 用于内部协程的wg
	wg sync.WaitGroup
}

// 新建基础的FileWriter
//
//	dir为文件位置，bufferSize为缓冲区大小，rotateSize为分割每个文件大小，maxLogFile为最大日志数量
func NewSingleFileWriter(dir string, bufferSize, rotateSize int64, maxLogFile int) *FileWriter {
	var options []OptionFunc
	if rotateSize > 0 {
		options = append(options, MaxSize(rotateSize))
	}
	if maxLogFile > 0 {
		options = append(options, MaxCount(maxLogFile))
	}
	w, err := New(dir, options...)
	if err != nil {
		panic(err)
	}
	return w
}

// 新建FileWriter
func New(path string, opts ...OptionFunc) (*FileWriter, error) {
	opt := defaultOption
	for _, f := range opts {
		f(&opt)
	}

	name := filepath.Base(path)
	dir := filepath.Dir(path)
	_, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			err = os.MkdirAll(dir, 0o755)
			if err != nil {
				return nil, errors.Errorf("create dir %s error: %s", dir, err)
			}
		} else {
			return nil, err
		}
	}

	fileList, err := getRotateFileList(dir, name, opt.RotateFormat)
	if err != nil {
		return nil, err
	}

	current, err := newFile(path)
	if err != nil {
		return nil, err
	}

	fw := &FileWriter{
		opt:         opt,
		dir:         dir,
		name:        name,
		notifyClose: make(chan bool),
		logger:      log.New(os.Stderr, "flog ", log.LstdFlags),
		writeBuf:    make(chan *bytes.Buffer, opt.WriteBufSize),
		bufPool: &sync.Pool{
			New: func() interface{} {
				return new(bytes.Buffer)
			},
		},
		curRotateFormat: time.Now().Format(opt.RotateFormat),
		currentFile:     current,
		rotateFileList:  fileList,
	}

	// 获取最晚的编号
	var lastSplitNum int
	if fileList.Len() > 0 {
		rf := fileList.Front().Value.(rotateFile)
		if strings.Contains(rf.name, fw.curRotateFormat) {
			lastSplitNum = rf.index
		}
	}
	fw.curSplitNum = lastSplitNum

	// 开启写入及检查协程
	fw.startDaemon()

	return fw, nil
}

// 实现io.Writer写入接口
func (f *FileWriter) Write(p []byte) (int, error) {
	// 检查文件是否关闭
	if atomic.LoadInt32(&f.closed) == 1 {
		return 0, errors.New("current filewriter already closed")
	}

	// 由于写入是异步操作，为防止写入时数据发生变化，将其先存入buf中
	buf := f.getBuf()
	buf.Write(p)

	// 立刻写入
	if f.opt.WriteTimeout == 0 {
		select {
		case <-f.notifyClose:
			return 0, errors.New("already closed, discard log")
		case f.writeBuf <- buf:
			return len(p), nil
		// 缓冲区被占用，返回错误
		default:
			return 0, errors.New("log channel is full, discard log")
		}
	}

	// 超时写入
	timeout := time.NewTimer(f.opt.WriteTimeout)
	select {
	case <-f.notifyClose:
		return 0, errors.New("already closed, discard log")
	case f.writeBuf <- buf:
		return len(p), nil
	// 写入超时，返回错误
	case <-timeout.C:
		return 0, errors.New("write log channel timeout, discard log")
	}
}

// 关闭文件写入
func (f *FileWriter) Close() error {
	if !atomic.CompareAndSwapInt32(&f.closed, 0, 1) {
		return errors.New("already closed")
	}
	close(f.notifyClose)
	// 避免同时close，导致select错误
	time.Sleep(time.Millisecond)
	close(f.writeBuf)
	// 等待异步协程结束
	f.wg.Wait()
	return nil
}

// 写入及检查分割操作
func (f *FileWriter) startDaemon() {
	f.wg.Add(1)

	go func() {
		defer f.wg.Done()

		// 聚合缓冲区
		aggBuf := new(bytes.Buffer)
		checkRotateTicker := time.NewTicker(f.opt.RotateInterval)
		flushTicker := time.NewTicker(f.opt.FlushInterval)
		var err error
		for {
			select {
			// 定时检查分割
			case t := <-checkRotateTicker.C:
				f.checkRotate(t)
			// 从写缓冲区读取数据塞入聚合缓冲区中，并重用buf
			case buf, ok := <-f.writeBuf:
				if ok {
					aggBuf.Write(buf.Bytes())
					f.reuseBuf(buf)
				}
			// 从待写入区读取并写入文件，并重置待写入区
			case <-flushTicker.C:
				if aggBuf.Len() > 0 {
					err = f.write(aggBuf.Bytes())
					if err != nil {
						f.logger.Printf("write log error: %s", err)
					}
					aggBuf.Reset()
				}
			case <-f.notifyClose:
			}
			// 检查文件是否关闭，如未关闭则继续
			if atomic.LoadInt32(&f.closed) != 1 {
				continue
			}

			// 文件关闭，写入剩下的数据
			err = f.write(aggBuf.Bytes())
			if err != nil {
				f.logger.Printf("write log error: %s", err)
			}
			for buf := range f.writeBuf {
				err = f.write(buf.Bytes())
				if err != nil {
					f.logger.Printf("write log error: %s", err)
				}
				f.reuseBuf(buf)
			}
			break
		}
	}()
}

// 写入数据
func (f *FileWriter) write(p []byte) error {
	if f.currentFile == nil {
		return errors.New("current file is empty")
	}
	_, err := f.currentFile.write(p)
	return err
}

// 检查文件分割
func (f *FileWriter) checkRotate(t time.Time) {
	if f.opt.MaxCount != 0 {
		// 若大于最大文件数，则删除文件
		for f.rotateFileList.Len() > f.opt.MaxCount {
			rt := f.rotateFileList.Remove(f.rotateFileList.Back()).(rotateFile)
			filePath := filepath.Join(f.dir, rt.name)
			err := os.Remove(filePath)
			if err != nil {
				f.logger.Printf("remove file %s error: %s", filePath, err)
			}
		}
	}

	// 检查条件并分割文件
	curRotateFormat := t.Format(f.opt.RotateFormat)
	if curRotateFormat != f.curRotateFormat ||
		(f.opt.MaxSize != 0 && f.currentFile.size() > f.opt.MaxSize) {
		// 关闭当前文件，防止写入
		err := f.currentFile.close()
		if err != nil {
			f.logger.Printf("close current file error: %s", err)
		}

		// 重命名文件
		var rotateFileName string
		if f.curSplitNum == 0 {
			rotateFileName = fmt.Sprintf("%s.%s", f.name, f.curRotateFormat)
		} else {
			rotateFileName = fmt.Sprintf("%s.%s.%03d", f.name, f.curRotateFormat, f.curSplitNum)
		}

		oldPath := filepath.Join(f.dir, f.name)
		newPath := filepath.Join(f.dir, rotateFileName)
		err = os.Rename(oldPath, newPath)
		if err != nil {
			f.logger.Printf("rename file %s to %s error: %s", oldPath, newPath, err)
			return
		}

		// 塞入新文件信息
		f.rotateFileList.PushFront(rotateFile{name: rotateFileName})
		if curRotateFormat != f.curRotateFormat {
			f.curRotateFormat = curRotateFormat
			f.curSplitNum = 0
		} else {
			f.curSplitNum++
		}

		// 重新创建当前文件
		f.currentFile, err = newFile(filepath.Join(f.dir, f.name))
		if err != nil {
			f.logger.Printf("create log file error: %s", err)
		}
	}
}

// 放入对象池，用于重用
func (f *FileWriter) reuseBuf(buf *bytes.Buffer) {
	buf.Reset()
	f.bufPool.Put(buf)
}

// 获取对象池中可重用的buffer
func (f *FileWriter) getBuf() *bytes.Buffer {
	return f.bufPool.Get().(*bytes.Buffer)
}
