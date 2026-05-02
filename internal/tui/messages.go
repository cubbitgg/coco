package tui

type LaunchContainersMsg struct{ Folders []string }
type LaunchOpenCodeMsg struct{}
type ContainerStartedMsg struct {
	ID   int
	Name string
}
type ContainerOutputMsg struct {
	ID   int
	Data []byte
}
type ContainerExitedMsg struct {
	ID       int
	ExitCode int
}
