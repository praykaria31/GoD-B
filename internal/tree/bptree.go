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
	numKeys  int
	key      [M]K
	value    [M]V
	children [M + 1]*bptreeNode[K, V]
	parent   *bptreeNode[K, V]
}

func newBptreeNode[K cmp.Ordered, V any](leaf bool, parentPointer *bptreeNode[K, V]) *bptreeNode[K, V] {
	node := &bptreeNode[K, V]{
		isLeaf:  leaf,
		numKeys: 0,
		parent:  parentPointer,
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
	err         error
}

func (t *BTree[K, V]) SplitBalanceLeaf(leafPointer *bptreeNode[K, V]) error {
	// leaf is bloated as of now ==> size > M - 1

	if leafPointer.numKeys < M {
		return errors.New("Leaf is not bloated enough, size < M ")
	}

	medianIndex := leafPointer.numKeys / 2

	newLeaf := newBptreeNode[K, V](true, leafPointer.parent)

	// Move keys/values to new leaf
	copy(newLeaf.key[0:], leafPointer.key[medianIndex:leafPointer.numKeys])
	copy(newLeaf.value[0:], leafPointer.value[medianIndex:leafPointer.numKeys])
	newLeaf.numKeys = leafPointer.numKeys - medianIndex

	// Shrink old leaf
	leafPointer.numKeys = medianIndex

	//SPLITTING DONE

	if leafPointer.parent == nil { // this leaf it self was the root
		// We need to create a new root
		// The median key (first key of right child) goes up
		t.SplitBalanceRoot(leafPointer, newLeaf, newLeaf.key[0])
	} else {
		// Normal internal balancing
		t.SplitBalanceInternal(leafPointer.parent, newLeaf.key[0], newLeaf)
	}

	return nil
}

func (t *BTree[K, V]) SplitBalanceInternal(internalPointer *bptreeNode[K, V], medianKey K, newChildPointer *bptreeNode[K, V]) {

	// the internal pointer is the node where the medianKey and the newChild pointer will be inserted
	// find the right index

	// Binary Search for insertion index
	l, r := 0, internalPointer.numKeys
	for l < r {
		mid := int(uint(l+r) >> 1)
		if internalPointer.key[mid] <= medianKey {
			l = mid + 1
		} else {
			r = mid
		}
	}
	insertIndex := l

	// if index == keys.size() => append key and childrenPointer

	if insertIndex == internalPointer.numKeys {
		// Case: Append to end
		internalPointer.key[internalPointer.numKeys] = medianKey
		internalPointer.children[internalPointer.numKeys+1] = newChildPointer
		internalPointer.numKeys++
	} else {
		// Shift keys to the right
		copy(internalPointer.key[insertIndex+1:], internalPointer.key[insertIndex:internalPointer.numKeys])
		internalPointer.key[insertIndex] = medianKey

		// Shift children to the right
		copy(internalPointer.children[insertIndex+2:], internalPointer.children[insertIndex+1:internalPointer.numKeys+1])
		internalPointer.children[insertIndex+1] = newChildPointer

		internalPointer.numKeys++
	}

	// insertion done now

	// If Size after Insertion is <= M - 1 Stop the recursion
	if internalPointer.numKeys < M {
		return
	}

	// else if size >= M ==> THEN split the nodes find the median distribute keys and children pointers and then remove the median and
	midIndex := internalPointer.numKeys / 2
	promoteKey := internalPointer.key[midIndex] // this key goes UP to parent

	// create new right sibling ==> internal node
	newInternal := newBptreeNode[K, V](false, internalPointer.parent)

	// move keys to right sibling ==> strictly after median
	copy(newInternal.key[0:], internalPointer.key[midIndex+1:internalPointer.numKeys])

	// move children to right sibling
	copy(newInternal.children[0:], internalPointer.children[midIndex+1:internalPointer.numKeys+1])

	newInternal.numKeys = internalPointer.numKeys - (midIndex + 1)

	// IMPORTANT: update parent pointers for all children moved to the new node
	for i := 0; i <= newInternal.numKeys; i++ {
		newInternal.children[i].parent = newInternal
	}

	// shrink the left node
	internalPointer.numKeys = midIndex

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
	newRoot.key[0] = medianKey
	newRoot.numKeys = 1

	// update the old root and it's sibling to be the children for the new root
	newRoot.children[0] = oldRoot
	newRoot.children[1] = newChild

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

	var res InsertResponse[K, V]
	leaf := findRes.leafPointer
	index := findRes.keyIndex

	// CASE 2 : It Already Exists
	if index < leaf.numKeys && leaf.key[index] == key {
		// do nothing
		res.leafPointer = leaf
		res.keyIndex = index
		res.err = nil
		return res
	}

	// CASE 1 & 3: Insert New Key
	if index == leaf.numKeys {
		// CASE 1: Append to end
		leaf.key[leaf.numKeys] = key
		leaf.value[leaf.numKeys] = value
		leaf.numKeys++
	} else {
		// CASE 3: Insert in middle (Shift required)

		// Shift elements to the right
		copy(leaf.key[index+1:], leaf.key[index:leaf.numKeys])
		copy(leaf.value[index+1:], leaf.value[index:leaf.numKeys])

		// Insert new element
		leaf.key[index] = key
		leaf.value[index] = value
		leaf.numKeys++
	}

	res.leafPointer = leaf
	res.keyIndex = index
	res.err = nil

	// Check for Overflow
	if leaf.numKeys >= M {
		err := t.SplitBalanceLeaf(leaf)
		if err != nil {
			res.leafPointer = nil
			res.keyIndex = -1
			res.err = err
		}
	}

	return res
}

// Get function --> Getter function Encapsulated to get the value
func (t *BTree[K, V]) Get(key K) (V, bool) {
	res := t.FindLeaf(key)

	// check if index is valid and key matches
	if res.leafPointer != nil && res.keyIndex < res.leafPointer.numKeys && res.leafPointer.key[res.keyIndex] == key {
		return res.leafPointer.value[res.keyIndex], true
	}
	var zero V
	return zero, false
}

func (t *BTree[K, V]) FindLeaf(key K) FindLeafResponse[K, V] {

	res := FindLeafResponse[K, V]{
		leafPointer: nil,
		keyIndex:    -1,
	}

	curr := t.root

	// 1. traverse internal nodes with binary search
	for !curr.isLeaf {
		l, r := 0, curr.numKeys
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

	// 2. search in leaf node with binary Search
	l, r := 0, curr.numKeys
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

// to delete a key value entry
func (t *BTree[K, V]) Delete(key K) bool {
	// find the leaf node
	resp := t.FindLeaf(key)
	leaf := resp.leafPointer
	index := resp.keyIndex

	// check if key exists
	if index >= leaf.numKeys || leaf.key[index] != key {
		return false
	}

	// means key exists 
	// delete from leaf
	// shift elements left
	copy(leaf.key[index:], leaf.key[index+1:leaf.numKeys])
	copy(leaf.value[index:], leaf.value[index+1:leaf.numKeys])
	leaf.numKeys--

	// check for UNDERFLOW
	// min keys allowed is (M-1)/2
	minKeys := (M - 1) / 2

	if leaf.parent == nil {
		// if root is empty
		if leaf.numKeys == 0 {
			// tree is empty, but we keep the root as an empty leaf
		}
		return true
	}

	if leaf.numKeys < minKeys {
		t.handleUnderflow(leaf)
	}

	return true
}

// if underflow happens after delete we gotta see it 
func (t *BTree[K, V]) handleUnderflow(node *bptreeNode[K, V]) {
	if node.parent == nil {
		// ROOT HANDLING
		if !node.isLeaf && node.numKeys == 0 {
			// if root is internal and has 0 keys (1 child) make child the new root
			t.root = node.children[0]
			t.root.parent = nil
		}
		return
	}

	// get siblings
	parent := node.parent
	index := -1

	// find index of node in parent's children
	// linear scan is safe and fast enough for M=128
	for i := 0; i <= parent.numKeys; i++ {
		if parent.children[i] == node {
			index = i
			break
		}
	}

	// try BORROW FROM LEFT
	if index > 0 {
		leftSibling := parent.children[index-1]
		if leftSibling.numKeys > (M-1)/2 {
			t.borrowFromLeft(node, leftSibling, parent, index-1)
			return
		}
	}

	// try BORROW FROM RIGHT
	if index < parent.numKeys {
		rightSibling := parent.children[index+1]
		if rightSibling.numKeys > (M-1)/2 {
			t.borrowFromRight(node, rightSibling, parent, index)
			return
		}
	}

	// MERGE
	// if left sibling exists, merge with it
	if index > 0 {
		t.mergeNodes(parent.children[index-1], node, parent, index-1)
	} else {
		// merge with right sibling
		t.mergeNodes(node, parent.children[index+1], parent, index)
	}
}

func (t *BTree[K, V]) borrowFromLeft(node, left, parent *bptreeNode[K, V], separatorIndex int) {
	// move one key from left to node
	if node.isLeaf {
		// shift node keys right
		copy(node.key[1:], node.key[0:node.numKeys])
		copy(node.value[1:], node.value[0:node.numKeys])

		// move last key of left to first of node
		node.key[0] = left.key[left.numKeys-1]
		node.value[0] = left.value[left.numKeys-1]

		node.numKeys++
		left.numKeys--

		// update parent key
		parent.key[separatorIndex] = node.key[0]
	} else {
		// internal node borrw
		// shift node keys and children right
		copy(node.key[1:], node.key[0:node.numKeys])
		copy(node.children[1:], node.children[0:node.numKeys+1])

		// move parent key to node
		node.key[0] = parent.key[separatorIndex]

		// move last child of left to first of node
		node.children[0] = left.children[left.numKeys]
		node.children[0].parent = node

		// move last key of left to parent
		parent.key[separatorIndex] = left.key[left.numKeys-1]

		node.numKeys++
		left.numKeys--
	}
}

func (t *BTree[K, V]) borrowFromRight(node, right, parent *bptreeNode[K, V], separatorIndex int) {
	if node.isLeaf {
		// move first key of right to end of node
		node.key[node.numKeys] = right.key[0]
		node.value[node.numKeys] = right.value[0]
		node.numKeys++

		// shift right keys left
		copy(right.key[0:], right.key[1:right.numKeys])
		copy(right.value[0:], right.value[1:right.numKeys])
		right.numKeys--

		// update parent key
		parent.key[separatorIndex] = right.key[0]
	} else {
		// internal node
		// move parent key to end of node
		node.key[node.numKeys] = parent.key[separatorIndex]

		// move first child of right to end of node
		node.children[node.numKeys+1] = right.children[0]
		node.children[node.numKeys+1].parent = node

		node.numKeys++

		// move first key of right to parent
		parent.key[separatorIndex] = right.key[0]

		// shift right keys and children left
		copy(right.key[0:], right.key[1:right.numKeys])
		copy(right.children[0:], right.children[1:right.numKeys+1])
		right.numKeys--
	}
}

func (t *BTree[K, V]) mergeNodes(left, right, parent *bptreeNode[K, V], separatorIndex int) {
	// merge right into left
	if left.isLeaf {
		// copy keys/values from right to left
		copy(left.key[left.numKeys:], right.key[0:right.numKeys])
		copy(left.value[left.numKeys:], right.value[0:right.numKeys])
		left.numKeys += right.numKeys
	} else {
		// internal node merge
		// pull parent key down
		left.key[left.numKeys] = parent.key[separatorIndex]
		left.numKeys++

		// copy keys from right
		copy(left.key[left.numKeys:], right.key[0:right.numKeys])

		// copy children from right
		copy(left.children[left.numKeys:], right.children[0:right.numKeys+1])

		// update parents of moved children
		for i := 0; i <= right.numKeys; i++ {
			left.children[left.numKeys+i].parent = left
		}

		left.numKeys += right.numKeys
	}

	// remove right from parent
	// shift parent keys and children left
	copy(parent.key[separatorIndex:], parent.key[separatorIndex+1:parent.numKeys])
	copy(parent.children[separatorIndex+1:], parent.children[separatorIndex+2:parent.numKeys+1])
	parent.numKeys--

	// check parent for underflow
	minKeys := (M - 1) / 2
	if parent.numKeys < minKeys {
		t.handleUnderflow(parent)
	}
}
// =================================== B+ TREE DONE ===================================