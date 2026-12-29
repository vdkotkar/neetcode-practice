package main

import "fmt"

/*
You are given an array of CPU tasks, each labeled with a letter from A to Z, and a number n. Each CPU interval can be idle or allow the completion of one task. Tasks can be completed in any order, but there's a constraint: there has to be a gap of at least n intervals between two tasks with the same label.

Return the minimum number of CPU intervals required to complete all tasks.

Example 1:
Input: tasks = ["A","A","A","B","B","B"], n = 2
Output: 8
Explanation: A possible sequence is: A -> B -> idle -> A -> B -> idle -> A -> B.
After completing task A, you must wait two intervals before doing A again. The same applies to task B. In the 3rd interval, neither A nor B can be done, so you idle. By the 4th interval, you can do A again as 2 intervals have passed.

Example 2:
Input: tasks = ["A","C","A","B","D","B"], n = 1
Output: 6
Explanation: A possible sequence is: A -> B -> C -> D -> A -> B.
With a cooling interval of 1, you can repeat a task after just one other task.

Example 3:
Input: tasks = ["A","A","A", "B","B","B"], n = 3
Output: 10
Explanation: A possible sequence is: A -> B -> idle -> idle -> A -> B -> idle -> idle -> A -> B.
There are only two types of tasks, A and B, which need to be separated by 3 intervals. This leads to idling twice between repetitions of these tasks.
*/


/*
The core idea is to schedule the most frequent task first to force the maximum possible cooldown gaps, and then use all other tasks to fill those empty gaps.
Think of the schedule as a grid of rows (frames) rather than a single flat line.

Step-by-Step Visual Breakdown

Suppose tasks = [A, A, A, B, B, B, C] and n = 2.
• A appears 3 times (maxFreq = 3)
• B appears 3 times (tied for max frequency, so maxCount = 2 tasks have maxFreq)
• C appears 1 time

1. partCount := maxFreq - 1 (Number of full rows)

Place the most frequent task (A) down vertically to create separate frames. Because the last A does not need a trailing cooldown period after it finishes, you only create maxFreq - 1 full waiting frames.
text
Frame 1:  A  [ _ ]  [ _ ]
Frame 2:  A  [ _ ]  [ _ ]
Last:     A
Use code with caution.
• Here, partCount = 3 - 1 = 2 frames.

2. partLength := n + 1 (Width of each row)

In each frame, you execute A (1 slot) and then must wait n intervals before running A again. That makes the total width of each frame 1 + n.
text
Frame 1:  A   _   _    <-- width is n + 1 (1 + 2 = 3 slots)
Frame 2:  A   _   _    <-- width is n + 1 (1 + 2 = 3 slots)
Use code with caution.
• Multiplying partCount * partLength gives the total slots in the main grid (2 * 3 = 6 slots).

3. + maxCount (The final trailing row)

Now, place the remaining tasks into the empty [ _ ] slots. Because B also appears 3 times (maxFreq), its first two instances go into Frame 1 and Frame 2, and its 3rd instance spills over onto the final row alongside the last A:
text
Frame 1:  A   B   C    (3 slots)
Frame 2:  A   B  idle  (3 slots)
Last:     A   B        (maxCount = 2 slots)
Use code with caution.
• Every task tied for maxFreq will end up in that final row.
• So the final row has width maxCount (2 slots).
• Total intervals = (2 * 3) + 2 = 8.

Why if len(tasks) > minIntervals is Needed

What if we have extra distinct tasks like D, E, F that overflow the empty idle slots?
• You simply widen the existing frames (e.g., A B C D | A B E F | A B).
• Widening a frame increases the gap between identical tasks beyond n, which is always valid.
• Because zero idle slots remain in the entire schedule, the total time is simply the number of tasks: len(tasks)
*/

// Above solution is using mathematical formula. We can also come up with the solution using maxHeap, always execute the most frequent available task first so its cooldown starts as early as possible.

func leastInterval(tasks []byte, n int) int {
	var freq [26]int
	maxFreq := 0
	maxCount := 0

	// 1. Count frequencies and track the highest frequency
	for _, t := range tasks {
		idx := t - 'A'
		freq[idx]++
		if freq[idx] > maxFreq {
			maxFreq = freq[idx]
			maxCount = 1
		} else if freq[idx] == maxFreq {
			maxCount++
		}
	}

	// 2. Calculate frames: (maxFreq - 1) chunks of size (n + 1) + trailing maxCount tasks
	partCount := maxFreq - 1
	partLength := n + 1
	minIntervals := partCount*partLength + maxCount

	// 3. If tasks fill all idle slots and overflow, total intervals = len(tasks)
	if len(tasks) > minIntervals {
		return len(tasks)
	}
	return minIntervals
}

func main() {
	tasks := []byte{'A', 'A', 'A', 'B', 'B', 'B'}
	n := 2
	fmt.Println(leastInterval(tasks, n)) // Output: 8
}

