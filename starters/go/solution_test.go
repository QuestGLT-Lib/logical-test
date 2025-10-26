package assessment

import "testing"

func TestExample(t *testing.T) {
    tasks := []Task{
        {ID: 3, Title: "Deploy API", Completed: false},
        {ID: 1, Title: "Fix bug", Completed: true},
        {ID: 2, Title: "Build UI", Completed: false},
        {ID: 3, Title: "Duplicate", Completed: false},
        {ID: 4, Title: "   ", Completed: false},
    }
    got := ProcessTasks(tasks)
    if len(got) != 2 || got[0].ID != 2 || got[1].ID != 3 {
        t.Fatalf("unexpected result: %#v", got)
    }
}

func TestEmptyInput(t *testing.T) {
    if got := ProcessTasks([]Task{}); len(got) != 0 {
        t.Fatalf("expected empty result, got %#v", got)
    }
}

func TestCompletedDuplicateBeforeValid(t *testing.T) {
    tasks := []Task{
        {ID: 5, Title: "Old", Completed: true},
        {ID: 5, Title: "Keep me", Completed: false},
    }
    got := ProcessTasks(tasks)
    if len(got) != 1 || got[0].Title != "Keep me" {
        t.Fatalf("expected valid duplicate to remain, got %#v", got)
    }
}
