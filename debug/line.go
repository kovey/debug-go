package debug

import "sync/atomic"

type FileLine int

const (
	File_Line_Off  FileLine = 0
	File_Line_Show FileLine = 1
)

var fileLineSwitch atomic.Int32

func SetFileLine(fl FileLine) {
	fileLineSwitch.Store(int32(fl))
}

func fileLineIsShow() bool {
	return FileLine(fileLineSwitch.Load()) == File_Line_Show
}
