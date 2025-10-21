package todo

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Todo struct: menggunakan struct untuk menyimpan data todo
type Todo struct {
	ID    int
	Title string
	Done  bool
}

// Manager menyimpan semua data todo.
// Menggunakan map[int]*Todo untuk akses cepat dan pointer mutation,
// serta slice order untuk menyimpan urutan tampil.
type Manager struct {
	mu     sync.Mutex
	items  map[int]*Todo
	order  []int
	nextID int
}

// NewManager creates a new Manager
func NewManager() *Manager {
	// Contoh array statis (hanya untuk demo penggunaan array),
	// bukan untuk storage utama. Menunjukkan perbedaan array vs slice.
	var backupArr [3]string
	backupArr[0] = "backup-1"
	backupArr[1] = "backup-2"
	backupArr[2] = "backup-3"
	_ = backupArr // demo only

	return &Manager{
		items:  make(map[int]*Todo),
		order:  make([]int, 0),
		nextID: 1,
	}
}

// Add membuat Todo baru dan mengembalikan pointer ke Todo.
func (m *Manager) Add(title string) *Todo {
	m.mu.Lock()
	defer m.mu.Unlock()

	t := &Todo{
		ID:    m.nextID,
		Title: strings.TrimSpace(title),
		Done:  false,
	}
	m.items[t.ID] = t
	m.order = append(m.order, t.ID) // slice dipakai untuk urutan
	m.nextID++
	return t
}

// List mengembalikan salinan semua Todo sesuai order.
func (m *Manager) List() []*Todo {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]*Todo, 0, len(m.order))
	for _, id := range m.order {
		if t, ok := m.items[id]; ok {
			out = append(out, &Todo{ID: t.ID, Title: t.Title, Done: t.Done}) // return copy
		}
	}
	return out
}

// Get returns the pointer to Todo by id (nil if not found)
func (m *Manager) Get(id int) (*Todo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.items[id]
	return t, ok
}

// MarkDone mark todo as done using pointer mutation
func (m *Manager) MarkDone(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.items[id]
	if !ok {
		return errors.New("todo not found")
	}
	t.Done = true // pointer mutation
	return nil
}

// Update updates the title of a todo
func (m *Manager) Update(id int, newTitle string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.items[id]
	if !ok {
		return errors.New("todo not found")
	}
	t.Title = strings.TrimSpace(newTitle)
	return nil
}

// Delete removes a todo from map and removes id from order slice
func (m *Manager) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return errors.New("todo not found")
	}
	delete(m.items, id)

	// remove from order slice
	newOrder := make([]int, 0, len(m.order))
	for _, oid := range m.order {
		if oid != id {
			newOrder = append(newOrder, oid)
		}
	}
	m.order = newOrder
	return nil
}

// FormatTodo returns a printable line for a todo
func FormatTodo(t *Todo) string {
	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	return fmt.Sprintf("%d. %s %s", t.ID, status, t.Title)
}
