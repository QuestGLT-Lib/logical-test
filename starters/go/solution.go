package assessment

import "sort"

type Task struct {
    ID        int
    Title     string
    Completed bool
}

func ProcessTasks(tasks []Task) []Task {
    seenIDs := make(map[int]bool)
    result := make([]Task, 0)

    for _, task := range tasks {
        if seenIDs[task.ID] {
            continue
        }
        seenIDs[task.ID] = true

        if task.Completed {
            continue
        }
        if len(trimSpace(task.Title)) == 0 {
            continue
        }

        result = append(result, task)
    }

    sort.Slice(result, func(i, j int) bool {
        return result[i].ID < result[j].ID
    })
    return result
}

// Kept simple so no third-party package is needed.
func trimSpace(value string) string {
    start, end := 0, len(value)
    for start < end && (value[start] == ' ' || value[start] == '\t' || value[start] == '\n' || value[start] == '\r') {
        start++
    }
    for start < end && (value[end-1] == ' ' || value[end-1] == '\t' || value[end-1] == '\n' || value[end-1] == '\r') {
        end--
    }
    return value[start:end]
}
