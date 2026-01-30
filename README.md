## Coffee Shop Concurrency Challenge ☕

The coffee shop is slammed. Orders are processed sequentially and it's too slow.

### Your Task
Refactor `ProcessOrders` to process orders in parallel using goroutines and channels.

### Rules
- Do NOT change the `prep_time_ms` simulation
- No order may be dropped or processed twice
- Use goroutines ("Baristas") and channels
- Measure total execution time

### Goal
Total execution time should approach:
Total Work Time / Number of Workers

### How to Run
```bash
go run main.go
```

### Hints

<details>
<summary>Hint 1</summary>

Increasing `NumBaristas` does not reduce execution time.

Take a close look at how work is currently being done inside `ProcessOrders`.  
Are multiple baristas actually working **at the same time**, or just **taking turns**?

</details>

<details>
<summary>Hint 2</summary>

Each order should be prepared **exactly once**, but by **any available barista**.

Think about how you could:
- start multiple workers
- give them access to shared work
- and let them decide who does what next

</details>

<details>
<summary>Hint 3</summary>

Go provides standard library tools designed specifically for this kind of problem.

You may want to look into:
- `go` statements (for running work concurrently)
- `chan` (for safely handing work to available workers)
- `sync.WaitGroup` (for knowing when all work is finished)

Try to structure `ProcessOrders` so that:
- each barista runs independently
- each order is processed exactly once
- the function does not return until all work is complete

</details>
