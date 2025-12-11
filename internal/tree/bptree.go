package tree

import (
	"cmp"
	"errors"
)

const M = 128 // the maximum numberof childs a node can have ==> max number  of keys = 31

// bptree ==> B+ Tree
// k=> cmp.Ordered   ==> we can initialise B tree of K,Y where k is a key and key must be sorted so it would only be supported of data types that can be compared
// v could be of any type
// type Ordered interface {
// 	~int | ~int8 | ~int16 | ~int32 | ~int64 |
// 		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
// 		~float32 | ~float64 |
// 		~string
// }

type bptreeNode[K cmp.Ordered, V any] struct {
	isLeaf   bool
	key      []K // array of key
	value    []V // array of value
	children []*bptreeNode[K, V]
	parent   *bptreeNode[K, V]
}

func newBptreeNode[K cmp.Ordered, V any](leaf bool, parentPointer *bptreeNode[K, V]) *bptreeNode[K, V] {
	node := &bptreeNode[K, V]{
		isLeaf: leaf,
		key:    make([]K, 0, M-1), // length is 0 means initially 0 elements , but capacity is there
		parent: parentPointer,
	}
	if leaf {
		node.value = make([]V, 0, M-1)
	} else {
		node.children = make([]*bptreeNode[K, V], 0, M)
	}
	return node
}

type BTree[K cmp.Ordered, V any] struct {
	root *bptreeNode[K, V]
}

func NewBTree[K cmp.Ordered, V any]() *BTree[K, V] { // return an instance to a root for a new bptree
	return &BTree[K, V]{root: &bptreeNode[K, V]{isLeaf: true}}
}

// Response Types
type FindLeafResponse[K cmp.Ordered, V any] struct {
	leafPointer *bptreeNode[K, V] // pointer to the leaf node
	keyIndex    int               // index in the lead node
}

type InsertResponse[K cmp.Ordered, V any] struct {
	leafPointer *bptreeNode[K, V] // which odeis it stored
	keyIndex    int               // index of Key where it is stored
	err 		error
}

func (t *BTree[K, V]) SplitBalanceLeaf(leafPointer *bptreeNode[K, V]) error {
	// leaf is bloated as of now ==> size > M - 1

	/*
		STEPS :
		1. Find median
		2. Create a new node of leaf true and asign its parrent as the parrent of current node
		3. Shift all the entries from median to end in the right node
		4. pass the newChildPointer, medianKey as arguements to the SplitBalanceInternal recursive function
	*/

	if len(leafPointer.key) < M {
		return errors.New("Leaf is not bloated enough, size < M ")
	}

	medianIndex := len(leafPointer.key)/2 // 

	newLeaf := newBptreeNode(true,leafPointer.parent)

	for i:= medianIndex ; i <= len(leafPointer.key) - 1; i++ {
		newLeaf.key = append(newLeaf.key, leafPointer.key[i])
		newLeaf.value = append(newLeaf.value, leafPointer.value[i])
	}

	leafPointer.key = leafPointer.key[:medianIndex]
	leafPointer.value = leafPointer.value[:medianIndex]


	//SPLITTING DONE

	if leafPointer.parent == nil { // this leaf it self was the root 
        // We need to create a new root
        // The median key (first key of right child) goes up
        t.SplitBalanceRoot( leafPointer, newLeaf, newLeaf.key[0])
    } else {
        // Normal internal balancing
        t.SplitBalanceInternal(leafPointer.parent, newLeaf.key[0], newLeaf)
    }

	return nil
}

func (t *BTree[K, V]) SplitBalanceInternal( internalPointer *bptreeNode[K, V] ,medianKey K, newChildPointer *bptreeNode[K, V]) {

	// the internal pointer is the node where the medianKey and the newChild pointer will be inserted
	// find the right index 
	
	insertIndex := 0
    for insertIndex < len(internalPointer.key) {
        if internalPointer.key[insertIndex] > medianKey {
            break
        }
        insertIndex++
    }


	// if index == keys.size() => append key and childrenPointer
	
    if insertIndex == len(internalPointer.key) {
        // Case: Append to end
        internalPointer.key = append(internalPointer.key, medianKey)
        internalPointer.children = append(internalPointer.children, newChildPointer)
    } else {
		// else if index < keys.size() ===> there i ssome key whihc is taking your place ( they are larger than you cuz ideally if you would eb teh greatest all will be lower than youand you should have been appended not pushed inbetween ) ==> for this case shift the entries and create a new hole and push key and childpointer there 
        
        
        // grow keys slice by 1 size 
        var zeroK K
        internalPointer.key = append(internalPointer.key, zeroK)
        // shift keys to the right
        copy(internalPointer.key[insertIndex+1:], internalPointer.key[insertIndex:])
        // insert key
        internalPointer.key[insertIndex] = medianKey

        // grow children slice by 1
        internalPointer.children = append(internalPointer.children, nil)
        // shift children to the right (starting from insertIndex + 1)
        copy(internalPointer.children[insertIndex+2:], internalPointer.children[insertIndex+1:])
        // insert child
        internalPointer.children[insertIndex+1] = newChildPointer
    }


	// insertion done now

	// If Size after Insertion is <= M - 1 Stop the recursion 
	if len(internalPointer.key) < M {
        return
    }

	// else if size >= M ==> THEN split the nodes find the median distribute keys and children pointers and then remove the median and 
	midIndex := len(internalPointer.key) / 2
    promoteKey := internalPointer.key[midIndex] // this key goes UP to parent

    // create new right sibling ==> internal node
    newInternal := newBptreeNode[K, V](false, internalPointer.parent)

    // move keys to right sibling ==> strictly after median
    // keys[midIndex+1:]
    newInternal.key = append(newInternal.key, internalPointer.key[midIndex+1:]...)
    
    // move children to right sibling
    // children[midIndex+1:]  <-- This correctly takes the child to the RIGHT of the median
    newInternal.children = append(newInternal.children, internalPointer.children[midIndex+1:]...)

    // IMPORTANT: update parent pointers for all children moved to the new node
    for _, child := range newInternal.children {
        child.parent = newInternal
    }

    // shrink the left node
    // keep keys before median
    internalPointer.key = internalPointer.key[:midIndex]
    // keep children up to median (inclusive this time to prevent orphan children afeter median moved up)
    // this correctly keeps the child to the LEFT of the median as the rightmost pointer of this nod
    internalPointer.children = internalPointer.children[:midIndex+1]



	if internalPointer.parent == nil {
		// IF parrent of this internalPointer is nill means it was the root which got splitted so in that case we call the SplitBalanceRoot
        t.SplitBalanceRoot(internalPointer, newInternal, promoteKey)
    } else {
		// recursivley balance the parrent
        t.SplitBalanceInternal(internalPointer.parent, promoteKey, newInternal)
	}
}

func (t *BTree[K, V]) SplitBalanceRoot(oldRoot *bptreeNode[K, V], newChild *bptreeNode[K, V], medianKey K) {
	// responsible for creating new root and assigign the last old root and it's new siblings as child to the new root 

	newRoot := newBptreeNode[K, V](false, nil)

	// insert the new median into the new root 
	newRoot.key = append(newRoot.key, medianKey)

	// update the old root and it's sibling to be the children for the new root
	newRoot.children = append(newRoot.children, oldRoot)
	newRoot.children = append(newRoot.children, newChild)

	// assign the oldRoot and it's sibling the new root as their parrent
	newChild.parent = newRoot
	oldRoot.parent = newRoot

	// new root assigned to the B+ tree
	t.root = newRoot

	return 
}

func (t *BTree[K, V]) Insert(key K, value V) InsertResponse[K, V] { 

	// step  : Find Leaf For This Key to Reside In.
	var findRes FindLeafResponse[K, V] = t.FindLeaf(key)

	var res InsertResponse[K,V]
	// 3 cases
	//  it does not exists ( index = sze of the key array )
	//  it does exist ( this key already lies there )
	// a larger value exists in it's place (findRes.leafPointer.key[findRes.keyIndex] > key)

	if len(findRes.leafPointer.key) == findRes.keyIndex {
		// CASE 1 : It Does not Exist

		// 2 cases here too
		// before insertion size < M - 1   ==> can insert safely
		// before insertion size == M - 1  ==> need to split

		findRes.leafPointer.key = append(findRes.leafPointer.key, key)       // put key
		findRes.leafPointer.value = append(findRes.leafPointer.value, value) // put value



		res.leafPointer = findRes.leafPointer
		res.keyIndex = findRes.keyIndex

		//	Handling for CASE 1.2
		if len(findRes.leafPointer.key) > M-1 {
			
			err := t.SplitBalanceLeaf(findRes.leafPointer);

			if(err != nil) {
				res.leafPointer = nil
				res.keyIndex = -1
				res.err = err
			}
		}
	} else {

		if findRes.leafPointer.key[findRes.keyIndex] == key {
			// CASE 2 : It Already Exists
			// do nothing

			res.leafPointer = findRes.leafPointer
			res.keyIndex = findRes.keyIndex
			res.err = nil;
		} else {

			// CASE 3 : A Larger Value is taking up it's spcae

			// right shift all the key value pairs and make a hole for this key and it's value
			var zeroK K
            var zeroV V
            findRes.leafPointer.key = append(findRes.leafPointer.key, zeroK)
            findRes.leafPointer.value = append(findRes.leafPointer.value, zeroV)

            // shift elements to the right from keyIndex
            copy(findRes.leafPointer.key[findRes.keyIndex+1:], findRes.leafPointer.key[findRes.keyIndex:])
            copy(findRes.leafPointer.value[findRes.keyIndex+1:], findRes.leafPointer.value[findRes.keyIndex:])

            // insert the new key and value at the hole
            findRes.leafPointer.key[findRes.keyIndex] = key
            findRes.leafPointer.value[findRes.keyIndex] = value

            res.leafPointer = findRes.leafPointer
            res.keyIndex = findRes.keyIndex

            // two cases here 
            // after shift either the size becomes > M - 1
            // or it remains <= M - 1
            if len(findRes.leafPointer.key) <= M-1 {
                // CASE 3.1  ==> after shift the size remains <= M - 1
                // Safe, no splitting needed
                res.err = nil
            } else {
                // CASE 3.2  ==> after shift size becomes > M - 1
                // splitting and recursive balancing
                err := t.SplitBalanceLeaf(findRes.leafPointer)

                if(err != nil) {
                    res.leafPointer = nil
                    res.keyIndex = -1
                    res.err = err
                }
            }
			
		}
	}

	return res;
}

// Get function --> Getter function Encapsulated to get the value 
func (t *BTree[K, V]) Get(key K) (V, bool) {
    res := t.FindLeaf(key)
    // Check if index is valid and key matches
    if res.leafPointer != nil && res.keyIndex < len(res.leafPointer.key) && res.leafPointer.key[res.keyIndex] == key {
        return res.leafPointer.value[res.keyIndex], true
    }
    var zero V
    return zero, false
}

func (t *BTree[K, V]) FindLeaf(key K) FindLeafResponse[K, V] { 

	// response will be like FindLeafResoinse
	res := FindLeafResponse[K, V]{
		leafPointer: nil,
		keyIndex:    -1,
	}

	// ====================================   LINEAR APPROACH =============================
	curr := t.root // curr -> pointer, initialy pointing at root thiw will traverse the tree

	for !curr.isLeaf {
		j := 0
		for j = 0; j < len(curr.key); j++ {
			if curr.key[j] <= key {
				continue
			} else {
				break
			}
		}
		// if the loop ended means the right most child will have the key, else if a match is found then j is tha match so in any case we will assign i as j
		curr = curr.children[j]
	}

	res.leafPointer = curr
	// we find the index now
	ind := 0
	for ind < len(curr.key) {
		if curr.key[ind] >= key {
			break
		}
		ind++
	}

	res.keyIndex = ind
	// if the key exists ==> ind is the index where it will be foundin the leaf node
	// if it does not exists ==> index will be the position where it should be inserted.

	// curr is a leaf node now
	return res
}
func (t *BTree[K, V]) FindLeafBinary(key K) FindLeafResponse[K, V] { 

    res := FindLeafResponse[K, V]{
        leafPointer: nil,
        keyIndex:    -1,
    }

    curr := t.root 

    // 1. Traverse Internal Nodes with Binary Search
    for !curr.isLeaf {
        l, r := 0, len(curr.key)
        for l < r {
            mid := int(uint(l+r) >> 1)
            if curr.key[mid] <= key {
                l = mid + 1
            } else {
                r = mid
            }
        }
        j := l
        curr = curr.children[j]
    }

    res.leafPointer = curr
    
    // 2. Search in Leaf Node with Binary Search
    l, r := 0, len(curr.key)
    for l < r {
        mid := int(uint(l+r) >> 1)
        if curr.key[mid] < key {
            l = mid + 1
        } else {
            r = mid
        }
    }
    ind := l

    res.keyIndex = ind
    return res
}
