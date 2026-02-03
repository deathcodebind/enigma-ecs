package ecs

// AppExit 事件用于指示应用应该退出
type AppExit struct {
	ExitCode int
	Reason   string
}

// Emit 将退出事件写入事件流（非阻塞）
func (ae *AppExit) Emit(app *Application) {
	if app == nil {
		return
	}
	writer := app.GetEventWriter()
	if writer == nil {
		return
	}
	writer.Write(ae)
}
