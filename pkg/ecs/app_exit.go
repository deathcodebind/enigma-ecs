package ecs

// AppExit 事件用于指示应用应该退出
type AppExit struct {
	ExitCode int
	Reason   string
}

// Emit 通过退出通道触发应用退出
func (ae *AppExit) Emit(app *Application) {
	app.Exit()
}
