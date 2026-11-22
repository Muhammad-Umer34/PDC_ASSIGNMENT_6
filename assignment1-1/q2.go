package cos418_hw1_1

import (
	"bufio"
	"io"
	"os"
	"strconv"
)

// Sum numbers from channel `nums` and output sum to `out`.
// You should only output to `out` once.
// Do NOT modify function signature.
func sumWorker(nums chan int, out chan int) {
	partial := 0
	for v := range nums {
		partial += v
	}
	out <- partial
}

// Read integers from the file `fileName` and return sum of all values.
// This function must launch `num` go routines running
// `sumWorker` to find the sum of the values concurrently.
// You should use `checkError` to handle potential errors.
// Do NOT modify function signature.
func sum(num int, fileName string) int {
	f, err := os.Open(fileName)
	checkError(err)
	defer f.Close()

	elems, err := readInts(f)
	checkError(err)

	nums := make(chan int, len(elems))
	out := make(chan int, num)

	for i := 0; i < num; i++ {
		go sumWorker(nums, out)
	}

	for _, v := range elems {
		nums <- v
	}
	close(nums)

	total := 0
	for i := 0; i < num; i++ {
		total += <-out
	}
	return total
}

// Read a list of integers separated by whitespace from `r`.
// Return the integers successfully read with no error, or
// an empty slice of integers and the error that occurred.
// Do NOT modify function.
func readInts(r io.Reader) ([]int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	var elems []int
	for scanner.Scan() {
		val, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return elems, err
		}
		elems = append(elems, val)
	}
	return elems, nil
}
