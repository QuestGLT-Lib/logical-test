using System;
using System.Collections.Generic;
using System.Linq;

record TaskItem(int Id, string Title, bool Completed);

class Program
{
    static List<TaskItem> ProcessTasks(List<TaskItem> tasks)
    {
        var seenIds = new HashSet<int>();
        var result = new List<TaskItem>();

        foreach (var task in tasks)
        {
            if (seenIds.Contains(task.Id)) continue;
            seenIds.Add(task.Id);

            if (task.Completed) continue;
            if (string.IsNullOrWhiteSpace(task.Title)) continue;

            result.Add(task);
        }

        return result.OrderBy(task => task.Id).ToList();
    }

    static void Check(bool condition, string message)
    {
        if (!condition) throw new Exception("Check failed: " + message);
    }

    static void Main()
    {
        var example = new List<TaskItem>
        {
            new(3, "Deploy API", false),
            new(1, "Fix bug", true),
            new(2, "Build UI", false),
            new(3, "Duplicate", false),
            new(4, "   ", false)
        };

        var result = ProcessTasks(example);
        Check(result.Count == 2, "Example should return two tasks");
        Check(result[0].Id == 2 && result[1].Id == 3, "Example should be sorted");

        var duplicateCase = new List<TaskItem>
        {
            new(5, "Old", true),
            new(5, "Keep me", false)
        };
        var duplicateResult = ProcessTasks(duplicateCase);
        Check(duplicateResult.Count == 1, "Valid duplicate should remain");
        Check(duplicateResult[0].Title == "Keep me", "Should keep first valid task");

        Check(ProcessTasks(new List<TaskItem>()).Count == 0, "Empty input should return empty output");
        Console.WriteLine("Public checks passed.");
    }
}
