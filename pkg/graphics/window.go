package graphics

// WindowConfig holds configuration for creating a window
type WindowConfig struct {
	Width  uint32
	Height uint32
	Title  string
}

// Window represents a native window for rendering
type Window interface {
	// GetWidth returns the window width
	GetWidth() uint32

	// GetHeight returns the window height
	GetHeight() uint32

	// GetTitle returns the window title
	GetTitle() string

	// ShouldClose checks if the window should close
	ShouldClose() bool

	// Close closes the window
	Close()

	// Update processes window events
	Update()
}

// Renderer interface for graphics rendering
type Renderer interface {
	// Init initializes the renderer
	Init(window Window) error

	// BeginFrame starts a new frame
	BeginFrame() error

	// EndFrame ends the current frame and presents it
	EndFrame() error

	// Clear clears the render target
	Clear(r, g, b, a float32) error

	// Shutdown shuts down the renderer
	Shutdown() error
}
