package job

import "vidcrypt/internal/transcoder"

type Job struct {
	VideoID   string
	InputPath string
}

type Queue struct {
	jobs       chan Job
	transcoder *transcoder.Transcoder
}

func NewQueue(workers int, t *transcoder.Transcoder) *Queue {
	q := &Queue{
		jobs:       make(chan Job, 100),
		transcoder: t,
	}
	for i := 0; i < workers; i++ {
		go q.worker()
	}
	return q
}

func (q *Queue) Enqueue(j Job) {
	q.jobs <- j
}

func (q *Queue) worker() {
	for j := range q.jobs {
		q.transcoder.Process(j.VideoID, j.InputPath)
	}
}
