package memento

import "fmt"


// Memento is a behavioral design pattern that lets you save and restore the previous state of an object without revealing the details of its implementation.

// TextEditor is the originator that can save and restore its state
type TextEditor struct {
	content string
}

// NewTextEditor creates a new TextEditor
func NewTextEditor() *TextEditor {
	return &TextEditor{}
}

// Type appends text to the editor
func (e *TextEditor) Type(words string) {
	e.content += words
	fmt.Printf("Typed: %s\n", words)
}

// GetContent returns the current content
func (e *TextEditor) GetContent() string {
	return e.content
}

// TextEditorMemento stores the state of the TextEditor
type TextEditorMemento struct {
	State string
}

// NewTextEditorMemento creates a new memento with the given state
func NewTextEditorMemento(state string) *TextEditorMemento {
	return &TextEditorMemento{State: state}
}

// Save creates a memento of the current state
func (e *TextEditor) Save() *TextEditorMemento {
	fmt.Printf("Saved state: %s\n", e.content)
	return NewTextEditorMemento(e.content)
}

// Restore restores the state from a memento
func (e *TextEditor) Restore(memento *TextEditorMemento) {
	e.content = memento.State
	fmt.Printf("Restored state: %s\n", e.content)
}

// TextEditorUndoManager manages the undo stack for the TextEditor
type TextEditorUndoManager struct {
	history []*TextEditorMemento
}

// NewTextEditorUndoManager creates a new undo manager
func NewTextEditorUndoManager() *TextEditorUndoManager {
	return &TextEditorUndoManager{history: make([]*TextEditorMemento, 0)}
}

// Save saves the current state of the editor
func (m *TextEditorUndoManager) Save(editor *TextEditor) {
	m.history = append(m.history, editor.Save())
}

// Undo restores the last saved state
func (m *TextEditorUndoManager) Undo(editor *TextEditor) {
	n := len(m.history)
	if n == 0 {
		fmt.Println("Nothing to undo.")
		return
	}
	last := m.history[n-1]
	m.history = m.history[:n-1]
	editor.Restore(last)
}

func main() {
	editor := NewTextEditor()
	undoManager := NewTextEditorUndoManager()

	editor.Type("Hello, ")
	undoManager.Save(editor)

	editor.Type("world!")
	undoManager.Save(editor)

	editor.Type(" This is a test.")
	fmt.Println("Current content:", editor.GetContent())

	undoManager.Undo(editor)
	fmt.Println("After undo:", editor.GetContent())

	undoManager.Undo(editor)
	fmt.Println("After second undo:", editor.GetContent())

	undoManager.Undo(editor)
}
