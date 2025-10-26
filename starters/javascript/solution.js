function processTasks(tasks) {
  const seenIds = new Set();
  const result = [];

  for (const task of tasks) {
    if (seenIds.has(task.id)) continue;
    seenIds.add(task.id);

    if (task.completed) continue;
    if (!task.title.trim()) continue;

    result.push(task);
  }

  return result.sort((a, b) => a.id - b.id);
}

module.exports = { processTasks };
