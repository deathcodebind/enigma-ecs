package event

// EventWriter sends events into an event stream.
type EventWriter struct {
	ch chan any
}

// EventReader reads events from an event stream.
type EventReader struct {
	ch chan any
}

// NewEventStream creates a new event stream with a buffer size.
func NewEventStream(buffer int) (*EventWriter, *EventReader) {
	if buffer <= 0 {
		buffer = 1
	}
	ch := make(chan any, buffer)
	return &EventWriter{ch: ch}, &EventReader{ch: ch}
}

// Write attempts to send an event without blocking.
// Returns true if the event was sent, false if the channel is full or closed.
func (w *EventWriter) Write(event any) bool {
	if w == nil || w.ch == nil {
		return false
	}
	select {
	case w.ch <- event:
		return true
	default:
		return false
	}
}

// Read attempts to read an event without blocking.
// Returns (nil, false) if no event is available or the channel is closed.
func (r *EventReader) Read() (any, bool) {
	if r == nil || r.ch == nil {
		return nil, false
	}
	select {
	case evt, ok := <-r.ch:
		if !ok {
			return nil, false
		}
		return evt, true
	default:
		return nil, false
	}
}

// Close closes the event stream.
func (w *EventWriter) Close() {
	if w == nil || w.ch == nil {
		return
	}
	close(w.ch)
}
