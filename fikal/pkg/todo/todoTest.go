package todo

import "testing"

func TestAddListGetUpdateDeleteMark(t *testing.T) {
	m := NewManager()
	// add
	a := m.Add("task A")
	if a.ID == 0 {
		t.Fatalf("expected non-zero id")
	}
	if a.Title != "task A" {
		t.Fatalf("expected title task A got %s", a.Title)
	}

	// list contains it
	list := m.List()
	if len(list) != 1 {
		t.Fatalf("expected list len 1 got %d", len(list))
	}
	if list[0].Title != "task A" {
		t.Fatalf("expected title task A got %s", list[0].Title)
	}

	// get by id
	got, ok := m.Get(a.ID)
	if !ok || got == nil {
		t.Fatalf("expected to get item by id")
	}
	if got.Title != "task A" {
		t.Fatalf("unexpected title %s", got.Title)
	}

	// update
	if err := m.Update(a.ID, "task A updated"); err != nil {
		t.Fatalf("update error: %v", err)
	}
	gu, _ := m.Get(a.ID)
	if gu.Title != "task A updated" {
		t.Fatalf("expected updated title got %s", gu.Title)
	}

	// mark done
	if err := m.MarkDone(a.ID); err != nil {
		t.Fatalf("mark error: %v", err)
	}
	gu2, _ := m.Get(a.ID)
	if !gu2.Done {
		t.Fatalf("expected done true")
	}

	// delete
	if err := m.Delete(a.ID); err != nil {
		t.Fatalf("delete error: %v", err)
	}
	_, ok2 := m.Get(a.ID)
	if ok2 {
		t.Fatalf("expected item removed")
	}
}
