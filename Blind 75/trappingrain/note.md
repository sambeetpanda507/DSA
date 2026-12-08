# Trapping Rain Water — solution.go

## Intuition

Each bar has width 1. Water above it needs a boundary on both sides. The shorter boundary limits the water level because excess water spills over that side.

    water[i] = max(0, min(left[i], right[i]) - height[i])

For example, [3, 0, 2] traps 2 units above the middle bar, limited by the right boundary.

## How the code works

1. **Build left boundaries.** left[i] stores the tallest bar strictly before index i. leftMax starts at height[0]. From index 1 onward, store leftMax first, then update it with the current height. This order excludes the current bar. left[0] stays 0.
2. **Build right boundaries.** right[i] stores the tallest bar strictly after index i. Start rightMax at the last bar and move backward from the second-to-last index, again storing before updating. The last right entry stays 0.
3. **Sum water.** Choose the smaller boundary, subtract the current height, and add only positive amounts. A bar above the available water level contributes zero.

## Worked example

The input in main is [0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1].

| Index | Height | Left maximum | Right maximum | Water |
| --- | --- | --- | --- | --- |
| 0 | 0 | 0 | 3 | 0 |
| 1 | 1 | 0 | 3 | 0 |
| 2 | 0 | 1 | 3 | 1 |
| 3 | 2 | 1 | 3 | 0 |
| 4 | 1 | 2 | 3 | 1 |
| 5 | 0 | 2 | 3 | 2 |
| 6 | 1 | 2 | 3 | 1 |
| 7 | 3 | 2 | 2 | 0 |
| 8 | 2 | 3 | 2 | 0 |
| 9 | 1 | 3 | 2 | 1 |
| 10 | 2 | 3 | 1 | 0 |
| 11 | 1 | 3 | 0 | 0 |

Total: 1 + 1 + 2 + 1 + 1 = **6 units**.

At index 5, the bar is height 0 and the boundaries are 2 and 3. It holds min(2, 3) - 0 = 2 units.

## Why it works

The passes find the highest available boundary on each side. Water cannot rise above the shorter boundary, and those boundaries can contain water up to that level. Subtracting the bar height gives the space available for water.

Summing each position's nonnegative amount counts every unit once. For nonnegative heights, the first and last bars hold no water because each is missing an outer boundary.

## Complexity

- **Time: O(n).** Three separate linear passes still take linear time.
- **Extra space: O(n).** Two arrays of length n are allocated; remaining variables use constant space.

## Edge cases and common mistakes

- **Empty or nil input:** The current code panics at height[0]. If empty input is allowed, the smallest fix is to return 0 when len(height) < 3, before accessing any heights. This is a proposed fix only.
- **One or two bars:** The current code returns 0 for nonnegative heights.
- **Flat or monotonic heights:** No enclosed valley exists, so the result is 0.
- **Assumptions:** Heights are nonnegative and the total fits in Go's int type.
- **Checking only immediate neighbors:** A boundary can be several positions away. Use maxima over each entire side.
- **Using the taller boundary:** Water spills over the shorter side; use min, not max.
- **Adding negative amounts:** A bar above the water level contributes zero, not negative water.
- **Mixing definitions:** Some solutions include the current bar in their maxima. This code excludes it. Keep the array definition and loop order consistent.

## Alternatives

The current approach is a clear baseline because the boundary arrays are easy to inspect.

- **Repeated scans:** Find both maxima for every index. O(n²) time and O(1) extra space; simple but inefficient for large inputs.
- **Two pointers:** Move inward while tracking left and right maxima, processing the side with the smaller running maximum. That maximum already limits the water on its side. O(n) time and O(1) extra space; useful when memory matters, but requires a more careful correctness argument.

## Run and test

This Go module is named trappingrain. go.mod specifies Go 1.26.4. It uses the standard fmt and testing packages with no external dependencies.

Run from this directory:

    go run .
    go test ./...

The program should print 6. Existing table-driven tests cover this example (6 units) and [4, 2, 0, 3, 2, 5] (9 units). They do not currently cover empty input, short inputs, or monotonic inputs.

## Two pointer implementation

The updated solution uses two pointers instead of two extra arrays.

One pointer starts at the left side, and one pointer starts at the right side.

We also keep:

- `lMax`: the tallest bar seen so far from the left
- `rMax`: the tallest bar seen so far from the right
- `result`: the total trapped water

At each step, we compare `height[l]` and `height[r]`.

If the left bar is smaller, the left side decides how much water can be trapped there. We update `lMax` when we find a taller bar. Otherwise, we add `lMax - height[l]` to the result.

If the right bar is smaller or equal, the right side decides how much water can be trapped there. We update `rMax` when we find a taller bar. Otherwise, we add `rMax - height[r]` to the result.

This works because water is limited by the shorter side. When one side is lower, that side is the limit, so it is safe to calculate water there and move inward.

## Complexity for two pointers

- **Time: O(n).** Each pointer moves through the array once.
- **Extra space: O(1).** The solution only uses a few variables.

This uses less memory than the previous array approach because it does not create `left` and `right` arrays.
