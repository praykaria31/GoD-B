// package main

// import (
// 	"demo/internal/tree"
// 	"fmt"
// 	"time"
// )

// func main() {

// 	fmt.Println("=============== Starting the Engine ====================")

// 	t := tree.NewBTree[int,int]()
// 	count := 500000
// 	fmt.Println(" Inserting ",count," numbers in B tree ")
// 	start := time.Now()
	
// 	for i:= 1; i< count; i++ {
// 		t.Insert(i,i*10);
// 	} 
	
// 	end := time.Now();
// 	duration := (end.Sub(start).Nanoseconds())
	
// 	fmt.Println(" ============ INSERTION COMPLETE =========================")

// 	fmt.Println(" ============ READING NOW ================================")
	
// 	start = time.Now()
// 	for i :=1 ; i < count; i++ {
// 		_= t.FindLeafBinary(i);
// 		// val,_ := t.Get(i)
// 		// fmt.Println(" Key : ", i, " value : ",val,"\n")
// 	}


// 	end = time.Now()
// 	readLaten := (end.Sub(start).Nanoseconds())

// 	fmt.Println(" ======================= READING COMPLETE ========================")

// 	fmt.Println(" Analytics : ")
// 	fmt.Println(" Average Insertion : ", duration/int64(count),"ns");
// 	fmt.Println(" Average Reading : ", readLaten/int64(count),"ns");
// }


