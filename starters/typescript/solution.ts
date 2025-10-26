export type Task = {
  id: number;
  title: string;
  completed: boolean;
};

export function processTasks(tasks: Task[]): Task[] {
  const seenIds = new Set<number>();
  const result: Task[] = [];

  for (const task of tasks) {
    if (seenIds.has(task.id)) continue;
    seenIds.add(task.id);

    if (task.completed) continue;
    if (!task.title.trim()) continue;

    result.push(task);
  }

  return result.sort((a, b) => a.id - b.id);
}
