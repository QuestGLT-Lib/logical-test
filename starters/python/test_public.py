import unittest
from solution import process_tasks


class ProcessTasksTests(unittest.TestCase):
    def test_example(self):
        tasks = [
            {"id": 3, "title": "Deploy API", "completed": False},
            {"id": 1, "title": "Fix bug", "completed": True},
            {"id": 2, "title": "Build UI", "completed": False},
            {"id": 3, "title": "Duplicate", "completed": False},
            {"id": 4, "title": "   ", "completed": False},
        ]
        self.assertEqual(
            process_tasks(tasks),
            [
                {"id": 2, "title": "Build UI", "completed": False},
                {"id": 3, "title": "Deploy API", "completed": False},
            ],
        )

    def test_empty_input(self):
        self.assertEqual(process_tasks([]), [])

    def test_completed_duplicate_before_valid(self):
        tasks = [
            {"id": 5, "title": "Old", "completed": True},
            {"id": 5, "title": "Keep me", "completed": False},
        ]
        self.assertEqual(process_tasks(tasks), [tasks[1]])


if __name__ == "__main__":
    unittest.main()
