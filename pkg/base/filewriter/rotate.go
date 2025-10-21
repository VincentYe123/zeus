package filewriter

import (
	"container/list"
	"io/ioutil"
	"sort"
	"strconv"
	"strings"
	"time"
)

// 每个分割文件的相关信息
type rotateFile struct {
	// 分割时间
	unixTime int64
	// 分割编号
	index int
	// 文件名
	name string
}

// 解析单个分割文件
func parseSingleRotateFile(fileName, rotateName, rotateFormat string) (rotateFile, error) {
	rf := rotateFile{
		name: fileName,
	}

	// 切分文件后缀，例如：error.log.2019-07-25.001 => 2019-07-25, 001
	suffixes := strings.Split(
		strings.TrimLeft(fileName[len(rotateName):], "."),
		".")

	t, err := time.Parse(rotateFormat, suffixes[0])
	if err != nil {
		return rf, err
	}
	rf.unixTime = t.Unix()

	if len(suffixes) == 2 {
		index, e := strconv.Atoi(suffixes[1])
		if e != nil {
			return rf, e
		}
		rf.index = index
	}

	return rf, nil
}

// 获取当前目录下符合条件的分割文件信息列表
func getRotateFileList(dir, name, rotateFormat string) (*list.List, error) {
	fis, err := ioutil.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// 查找当前目录下文件，并获取符合条件的分割信息
	var items []rotateFile
	for _, fi := range fis {
		if strings.HasPrefix(fi.Name(), name) && fi.Name() != name {
			rt, e := parseSingleRotateFile(fi.Name(), name, rotateFormat)
			if e != nil {
				continue
			}
			items = append(items, rt)
		}
	}

	// 排序
	sort.Slice(items, func(i, j int) bool {
		if items[i].unixTime == items[j].unixTime {
			return items[i].index > items[j].index
		}
		return items[i].unixTime > items[j].unixTime
	})

	l := list.New()
	for _, item := range items {
		l.PushBack(item)
	}

	return l, nil
}
