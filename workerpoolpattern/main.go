package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	const numJobs = 5

	// create a buffered channel with jobs and results

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	//create pool of workers
	for w := 1; w < 3; w++ {
		worker(w, jobs, results)
	}

	// fill the job channel with tasks for workers

	for j := 0; j < 5; j++ {
		jobs <- j
	}

	close(jobs)

	// iterate over results of the jobs
	// this prevents main exiting before the workers are done
	for r := 1; r < numJobs; r++ {
		<-results
	}
	close(results)

	//Alternative

	var wg sync.WaitGroup

	jobs = make(chan int)
	results = make(chan int)

	for i := 1; i < 3; i++ {
		wg.Add(1)
		go worker_wg(i, jobs, results, &wg)
	}

	for j := 0; j < numJobs; j++ {
		jobs <- j
	}

	close(jobs)

	wg.Wait()

	close(results)

}

func worker(id int, jobs <-chan int, results chan<- int) {
	fmt.Printf("Worker %d waiting for jobs\n", id)
	for j := range jobs {
		fmt.Println("worker", id, "started job")
		time.Sleep(time.Second)
		fmt.Println("worker", id, " finished jon")
		results <- j * 2
	}
}

func worker_wg(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d waiting for jobs\n", id)
	for j := range jobs {
		fmt.Println("worker", id, "started job")
		time.Sleep(time.Second)
		fmt.Println("worker", id, " finished jon")
		results <- j * 2
	}
}
