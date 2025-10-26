import java.util.*;

public class Main {
    static class Task {
        int id;
        String title;
        boolean completed;

        Task(int id, String title, boolean completed) {
            this.id = id;
            this.title = title;
            this.completed = completed;
        }

        public String toString() {
            return id + ":" + title + ":" + completed;
        }
    }

    static List<Task> processTasks(List<Task> tasks) {
        Set<Integer> seenIds = new HashSet<>();
        List<Task> result = new ArrayList<>();

        for (Task task : tasks) {
            if (seenIds.contains(task.id)) continue;
            seenIds.add(task.id);

            if (task.completed) continue;
            if (task.title.trim().isEmpty()) continue;

            result.add(task);
        }

        result.sort(Comparator.comparingInt(task -> task.id));
        return result;
    }

    static void check(boolean condition, String message) {
        if (!condition) throw new AssertionError(message);
    }

    public static void main(String[] args) {
        List<Task> example = Arrays.asList(
            new Task(3, "Deploy API", false),
            new Task(1, "Fix bug", true),
            new Task(2, "Build UI", false),
            new Task(3, "Duplicate", false),
            new Task(4, "   ", false)
        );

        List<Task> result = processTasks(example);
        check(result.size() == 2, "Example should return two tasks");
        check(result.get(0).id == 2 && result.get(1).id == 3, "Example should be sorted");

        List<Task> duplicateCase = Arrays.asList(
            new Task(5, "Old", true),
            new Task(5, "Keep me", false)
        );
        List<Task> duplicateResult = processTasks(duplicateCase);
        check(duplicateResult.size() == 1, "Valid duplicate should remain");
        check(duplicateResult.get(0).title.equals("Keep me"), "Should keep first valid task");

        check(processTasks(Collections.emptyList()).isEmpty(), "Empty input should return empty output");
        System.out.println("Public checks passed.");
    }
}
