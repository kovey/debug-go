package debug

import "sync/atomic"

const (
	val_info DebugValue = 1
	val_dbug DebugValue = 2
	val_warn DebugValue = 3
	val_erro DebugValue = 4
	val_test DebugValue = 5
	val_none DebugValue = 6
)

const (
	Debug_Info DebugType = "info"
	Debug_Dbug DebugType = "dbug"
	Debug_Warn DebugType = "warn"
	Debug_Erro DebugType = "erro"
	Debug_Test DebugType = "test"
	Debug_None DebugType = "none"
)

var maps = DebugLevels{
	Debug_Info: val_info,
	Debug_Dbug: val_dbug,
	Debug_Warn: val_warn,
	Debug_Erro: val_erro,
	Debug_Test: val_test,
}

var level atomic.Int32

func init() {
	level.Store(int32(val_info))
}

func (d DebugLevels) CanShow(t DebugType) bool {
	l, ok := d[t]
	if !ok {
		return false
	}
	return l >= DebugValue(level.Load())
}

func (d DebugLevels) Get(t DebugType) DebugValue {
	if val, ok := d[t]; ok {
		return val
	}
	return val_none
}

func SetLevel(t DebugType) {
	level.Store(int32(maps.Get(t)))
}
