const test = require('node:test');
const assert = require('node:assert/strict');
const { processTasks } = require('./solution');

test('example', () => {
  const tasks = [
    { id: 3, title: 'Deploy API', completed: false },
    { id: 1, title: 'Fix bug', completed: true },
    { id: 2, title: 'Build UI', completed: false },
    { id: 3, title: 'Duplicate', completed: false },
    { id: 4, title: '   ', completed: false },
  ];
  assert.deepEqual(processTasks(tasks), [
    { id: 2, title: 'Build UI', completed: false },
    { id: 3, title: 'Deploy API', completed: false },
  ]);
});

test('empty input', () => {
  assert.deepEqual(processTasks([]), []);
});

test('completed duplicate before valid', () => {
  const tasks = [
    { id: 5, title: 'Old', completed: true },
    { id: 5, title: 'Keep me', completed: false },
  ];
  assert.deepEqual(processTasks(tasks), [tasks[1]]);
});
