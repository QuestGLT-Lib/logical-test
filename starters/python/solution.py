def process_tasks(tasks):
    seen_ids = set()
    result = []

    for task in tasks:
        if task["id"] in seen_ids:
            continue
        seen_ids.add(task["id"])

        if task["completed"]:
            continue
        if not task["title"].strip():
            continue

        result.append(task)

    return sorted(result, key=lambda task: task["id"])
