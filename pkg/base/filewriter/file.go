package filewriter

import "os"

// 每个单个文件
type File struct {
	// 文件大小
	curSize int64
	// 文件本身
	fp *os.File
}

// 文件大小
func (w *File) close() error {
	return w.fp.Close()
}

// 文件大小
func (w *File) size() int64 {
	return w.curSize
}

// 写入文件
func (w *File) write(p []byte) (n int, err error) {
	n, err = w.fp.Write(p)
	w.curSize += int64(n)
	return
}

// 新建单个文件
func newFile(path string) (*File, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	return &File{
		fp:      f,
		curSize: fi.Size(),
	}, nil
}
