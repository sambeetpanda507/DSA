package main

import "fmt"

func topKFrequent(nums []int, k int) []int {
	// Create a hash map of nums
	freq := make(map[int]int)
	for _, num := range nums {
		freq[num] += 1
	}

	// Create a max heap of freq k,v
	heap := NewHeap()
	for k, v := range freq {
		heap.Insert([]int{k, v})
	}

	ans := []int{}
	for range k {
		maxItem := heap.Remove()
		ans = append(ans, maxItem[0])
	}

	return ans
}

type MaxHeap struct {
	items [][]int
}

func NewHeap() *MaxHeap {
	return &MaxHeap{}
}

func (h *MaxHeap) HeapifyUp() {
	e := len(h.items) - 1
	i := e
	for i >= 0 {
		var p int = (i - 1) / 2
		if h.items[p][1] < h.items[i][1] {
			h.items[p], h.items[i] = h.items[i], h.items[p]
			i = p
		} else {
			break
		}
	}
}

func (h *MaxHeap) Insert(item []int) {
	h.items = append(h.items, item)
	h.HeapifyUp()
}

func (h *MaxHeap) Remove() []int {
	size := len(h.items)
	delItem := h.items[0]

	// Move the last item to the end of the slice
	h.items[0], h.items[size-1] = h.items[size-1], h.items[0]
	h.items = h.items[:size-1]
	h.HeapifyDown()
	return delItem
}

func (h *MaxHeap) HeapifyDown() {
	size := len(h.items)
	p := 0
	for p < size {
		l := p*2 + 1
		r := p*2 + 2
		largest := p
		if l < size && h.items[l][1] > h.items[largest][1] {
			largest = l
		}

		if r < size && h.items[r][1] > h.items[largest][1] {
			largest = r
		}

		if largest == p {
			break
		}

		h.items[p], h.items[largest] = h.items[largest], h.items[p]
		p = largest
	}
}

func main() {
	nums := []int{1, 1, 1, 2, 2, 3}
	k := 2
	fmt.Println(topKFrequent(nums, k))

}
