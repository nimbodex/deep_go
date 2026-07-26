package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Task struct {
	Identifier int
	Priority   int
}

type node struct {
	task     Task
	priority int
}

type Scheduler struct {
	nodes   []node
	indexes map[int]int
}

func NewScheduler() Scheduler {
	return Scheduler{
		indexes: make(map[int]int),
	}
}

func (s *Scheduler) AddTask(task Task) {
	if index, exists := s.indexes[task.Identifier]; exists {
		s.nodes[index] = node{task: task, priority: task.Priority}
		if !s.siftUp(index) {
			s.siftDown(index)
		}
		return
	}

	s.nodes = append(s.nodes, node{task: task, priority: task.Priority})
	s.indexes[task.Identifier] = len(s.nodes) - 1
	s.siftUp(len(s.nodes) - 1)
}

func (s *Scheduler) ChangeTaskPriority(taskID int, newPriority int) {
	index, exists := s.indexes[taskID]
	if !exists {
		return
	}

	oldPriority := s.nodes[index].priority
	s.nodes[index].priority = newPriority

	if newPriority > oldPriority {
		s.siftUp(index)
	} else if newPriority < oldPriority {
		s.siftDown(index)
	}
}

func (s *Scheduler) GetTask() Task {
	if len(s.nodes) == 0 {
		return Task{}
	}

	top := s.nodes[0]
	last := len(s.nodes) - 1
	s.swap(0, last)
	s.nodes[last] = node{}
	s.nodes = s.nodes[:last]
	delete(s.indexes, top.task.Identifier)
	s.siftDown(0)

	return top.task
}

func (s *Scheduler) siftUp(index int) bool {
	moved := false
	for index > 0 {
		parent := (index - 1) / 2
		if s.nodes[parent].priority >= s.nodes[index].priority {
			break
		}
		s.swap(parent, index)
		index = parent
		moved = true
	}
	return moved
}

func (s *Scheduler) siftDown(index int) {
	for {
		largest := index
		for _, child := range [2]int{2*index + 1, 2*index + 2} {
			if child < len(s.nodes) && s.nodes[child].priority > s.nodes[largest].priority {
				largest = child
			}
		}
		if largest == index {
			return
		}
		s.swap(index, largest)
		index = largest
	}
}

func (s *Scheduler) swap(i, j int) {
	s.nodes[i], s.nodes[j] = s.nodes[j], s.nodes[i]
	s.indexes[s.nodes[i].task.Identifier] = i
	s.indexes[s.nodes[j].task.Identifier] = j
}

func TestTrace(t *testing.T) {
	task1 := Task{Identifier: 1, Priority: 10}
	task2 := Task{Identifier: 2, Priority: 20}
	task3 := Task{Identifier: 3, Priority: 30}
	task4 := Task{Identifier: 4, Priority: 40}
	task5 := Task{Identifier: 5, Priority: 50}

	scheduler := NewScheduler()
	scheduler.AddTask(task1)
	scheduler.AddTask(task2)
	scheduler.AddTask(task3)
	scheduler.AddTask(task4)
	scheduler.AddTask(task5)

	task := scheduler.GetTask()
	assert.Equal(t, task5, task)

	task = scheduler.GetTask()
	assert.Equal(t, task4, task)

	scheduler.ChangeTaskPriority(1, 100)

	task = scheduler.GetTask()
	assert.Equal(t, task1, task)

	task = scheduler.GetTask()
	assert.Equal(t, task3, task)
}
