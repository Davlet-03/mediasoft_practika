package queue

import "testing"

func TestQueueEnqueueDequeue(t *testing.T) {
	var q Queue[int]
	q.Enqueue(10)
	q.Enqueue(20)

	if got, ok := q.Dequeue(); !ok || got != 10 {
		t.Fatalf("Dequeue() = %d, %v; want 10, true", got, ok)
	}
	if got, ok := q.Dequeue(); !ok || got != 20 {
		t.Fatalf("Dequeue() = %d, %v; want 20, true", got, ok)
	}
	if !q.IsEmpty() {
		t.Fatal("queue should be empty")
	}
}

func TestQueueWithStrings(t *testing.T) {
	var q Queue[string]
	q.Enqueue("first")
	if got, ok := q.Dequeue(); !ok || got != "first" {
		t.Fatalf("Dequeue() = %q, %v; want first, true", got, ok)
	}
}

func TestEmptyQueue(t *testing.T) {
	var q Queue[int]
	if _, ok := q.Dequeue(); ok {
		t.Fatal("Dequeue on empty queue should return false")
	}
}

func TestQueueLenAndIsEmpty(t *testing.T) {
	var q Queue[int]

	if q.Len() != 0 || !q.IsEmpty() {
		t.Fatal("new queue should be empty with length 0")
	}

	q.Enqueue(10)
	q.Enqueue(20)

	if q.Len() != 2 {
		t.Fatalf("Len() = %d; want 2", q.Len())
	}

	q.Dequeue()

	if q.Len() != 1 {
		t.Fatalf("Len() = %d; want 1", q.Len())
	}

	q.Dequeue()

	if q.Len() != 0 || !q.IsEmpty() {
		t.Fatal("queue should be empty after removing all elements")
	}
}
