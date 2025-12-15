package main

import (
	"cmp"
	"GOD-B/internal/tree"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"text/tabwriter"
	"time"
)

// Configuration
var sizes = []int{10_000, 100_000, 1_000_000}

type Result struct {
	InsertLatency   float64
	SeqReadLatency  float64
	RandReadLatency float64
	DeleteLatency   float64
}

func main() {
	fmt.Println("Starting Benchmark Suite...")
	fmt.Println("Tests: Insertion, Correction, Seq Read, Rand Read, Deletion, Correction")
	fmt.Println("----------------------------------------------------------------")

	// Store results: map[type_pair]map[size]Result
	results := make(map[string]map[int]Result)
	types := []string{"int/int", "float/float", "string/int", "string/string"}

	for _, t := range types {
		results[t] = make(map[int]Result)
	}

	for _, size := range sizes {
		fmt.Printf("\nRunning for Size: %d\n", size)

		// 1. int / int
		fmt.Print("  [int/int]       ")
		keysInt := generateIntKeys(size)
		valsInt := generateIntValues(size)
		results["int/int"][size] = runBench(size, keysInt, valsInt)
		fmt.Println("Done.")

		// 2. float / float
		fmt.Print("  [float/float]   ")
		keysFloat := generateFloatKeys(size)
		valsFloat := generateFloatValues(size)
		results["float/float"][size] = runBench(size, keysFloat, valsFloat)
		fmt.Println("Done.")

		// 3. string / int
		fmt.Print("  [string/int]    ")
		keysString := generateStringKeys(size)
		results["string/int"][size] = runBench(size, keysString, valsInt)
		fmt.Println("Done.")

		// 4. string / string
		fmt.Print("  [string/string] ")
		valsString := generateStringValues(size)
		results["string/string"][size] = runBench(size, keysString, valsString)
		fmt.Println("Done.")
	}

	printMatrices(results, types)
}

func runBench[K cmp.Ordered, V comparable](size int, keys []K, vals []V) Result {
	t := tree.NewBTree[K, V]()

	// 1. Insertion (Random Order)
	start := time.Now()
	for i, k := range keys {
		t.Insert(k, vals[i])
	}
	insertDuration := time.Since(start)

	// Correction Check: Verify all exist
	for i, k := range keys {
		v, found := t.Get(k)
		if !found || v != vals[i] {
			panic(fmt.Sprintf("Correction Failed: Key %v not found or value mismatch", k))
		}
	}

	// 2. Sequential Read
	sortedKeys := make([]K, len(keys))
	copy(sortedKeys, keys)
	sort.Slice(sortedKeys, func(i, j int) bool {
		return sortedKeys[i] < sortedKeys[j]
	})

	start = time.Now()
	for _, k := range sortedKeys {
		t.Get(k)
	}
	seqReadDuration := time.Since(start)

	// 3. Random Read
	start = time.Now()
	for _, k := range keys {
		t.Get(k)
	}
	randReadDuration := time.Since(start)

	// 4. Deletion
	start = time.Now()
	for _, k := range keys {
		if !t.Delete(k) {
			panic(fmt.Sprintf("Correction Failed: Failed to delete Key %v", k))
		}
	}
	deleteDuration := time.Since(start)

	// Correction Check: Verify all deleted
	for _, k := range keys {
		_, found := t.Get(k)
		if found {
			panic(fmt.Sprintf("Correction Failed: Key %v still exists after delete", k))
		}
	}

	return Result{
		InsertLatency:   float64(insertDuration.Nanoseconds()) / float64(size),
		SeqReadLatency:  float64(seqReadDuration.Nanoseconds()) / float64(size),
		RandReadLatency: float64(randReadDuration.Nanoseconds()) / float64(size),
		DeleteLatency:   float64(deleteDuration.Nanoseconds()) / float64(size),
	}
}

// Generators

func generateIntKeys(n int) []int {
	keys := make([]int, n)
	for i := 0; i < n; i++ {
		keys[i] = i
	}
	rand.Shuffle(n, func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	return keys
}

func generateIntValues(n int) []int {
	vals := make([]int, n)
	for i := 0; i < n; i++ {
		vals[i] = i * 10
	}
	return vals
}

func generateFloatKeys(n int) []float64 {
	keys := make([]float64, n)
	for i := 0; i < n; i++ {
		keys[i] = float64(i) * 1.1
	}
	rand.Shuffle(n, func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	return keys
}

func generateFloatValues(n int) []float64 {
	vals := make([]float64, n)
	for i := 0; i < n; i++ {
		vals[i] = float64(i) * 2.5
	}
	return vals
}

func generateStringKeys(n int) []string {
	keys := make([]string, n)
	for i := 0; i < n; i++ {
		keys[i] = fmt.Sprintf("key-%08d", i)
	}
	rand.Shuffle(n, func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	return keys
}

func generateStringValues(n int) []string {
	vals := make([]string, n)
	for i := 0; i < n; i++ {
		vals[i] = fmt.Sprintf("val-%08d", i)
	}
	return vals
}

// Output Formatting

func printMatrices(results map[string]map[int]Result, types []string) {
	fmt.Println("\n\n================================================================")
	fmt.Println("BENCHMARK RESULTS (Latency in ns/op)")
	fmt.Println("================================================================")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', tabwriter.AlignRight|tabwriter.Debug)

	// Matrix 1: Insertion
	fmt.Println("\nMATRIX 1: INSERTION LATENCY")
	printHeader(w)
	for _, t := range types {
		fmt.Fprintf(w, "%s\t", t)
		for _, size := range sizes {
			fmt.Fprintf(w, "%.0f\t", results[t][size].InsertLatency)
		}
		fmt.Fprintln(w, "")
	}
	w.Flush()

	// Matrix 2: Random Read
	fmt.Println("\nMATRIX 2: RANDOM READ LATENCY")
	printHeader(w)
	for _, t := range types {
		fmt.Fprintf(w, "%s\t", t)
		for _, size := range sizes {
			fmt.Fprintf(w, "%.0f\t", results[t][size].RandReadLatency)
		}
		fmt.Fprintln(w, "")
	}
	w.Flush()

	// Matrix 3: Sequential Read
	fmt.Println("\nMATRIX 3: SEQUENTIAL READ LATENCY")
	printHeader(w)
	for _, t := range types {
		fmt.Fprintf(w, "%s\t", t)
		for _, size := range sizes {
			fmt.Fprintf(w, "%.0f\t", results[t][size].SeqReadLatency)
		}
		fmt.Fprintln(w, "")
	}
	w.Flush()

	// Matrix 4: Deletion
	fmt.Println("\nMATRIX 4: DELETION LATENCY")
	printHeader(w)
	for _, t := range types {
		fmt.Fprintf(w, "%s\t", t)
		for _, size := range sizes {
			fmt.Fprintf(w, "%.0f\t", results[t][size].DeleteLatency)
		}
		fmt.Fprintln(w, "")
	}
	w.Flush()
}

func printHeader(w *tabwriter.Writer) {
	fmt.Fprintln(w, "Type\t10^4\t10^5\t10^6\t")
	fmt.Fprintln(w, "----\t----\t----\t----\t")
}
