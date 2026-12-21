// Copyright 2024 Harald Albrecht.
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may not
// use this file except in compliance with the License. You may obtain a copy
// of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
// WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
// License for the specific language governing permissions and limitations
// under the License.

package cpus

import (
	"bytes"
	"errors"
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"

	"github.com/thediveo/faf"
)

// List is a list of CPU [from...to] ranges. (Logical) CPU numbers are starting
// from zero. Lists are immutable.
//
// The behavior of operations on Lists that are not in canonical form is
// undefined. In the canonical form of a List all its ranges are non-overlapping
// and in each range the first “from” element must be less or equal to the
// second “to” element.
type List [][2]uint

// String returns the CPU list in textual format, with the individual ranges
// “x-y” separated by “,” and single CPU ranges collapsed into single CPU
// numbers “x” instead of an “x-x” range.
func (l List) String() string {
	var b strings.Builder
	for idx, cpurange := range l {
		if idx > 0 {
			b.WriteString(",")
		}
		if cpurange[0] == cpurange[1] {
			fmt.Fprintf(&b, "%d", cpurange[0])
			continue
		}
		fmt.Fprintf(&b, "%d-%d", cpurange[0], cpurange[1])
	}
	return b.String()
}

// NewList returns a new CPU List for the given text. If the text is malformed
// then an error is returned instead.
//
// The list textual format is a sequence of zero or more CPU ranges or single
// CPU numbers, separated by comma. A CPU range is in the form “from-to”, where
// “from” and “to” are non-negative CPU numbers separated by a minus sign as the
// poor-ASCII-people's dash surrogate.
//
// Any trailing “\n” (or similar) is also an error.
//
// Valid CPU lists:
//   - “” (empty CPU list)
//   - “42”
//   - “1,2,42-666”
//
// Invalid CPU lists (non-exhaustive examples):
//   - “666,” (invalid trailing comma)
//   - “666,,42” (invalid repeated comma)
//   - “42-” (missing range end)
//   - “42,foobar” (garbage)
func NewList(text []byte) (List, error) {
	bstr := faf.NewBytestring(text)
	// nota bene: not using make(...) saves us somehow 3 allocs overall and
	// decreases memory consumption. compiler optimization??
	l := List{}
	for {
		// nothing more, we're at the end of text/line, so we're successfully
		// done.
		if bstr.EOL() {
			return l, nil
		}
		// we now expect a CPU number and if there is nothing else following,
		// we're also done, adding the CPU number as a single CPU range to our
		// list.
		from, ok := bstr.Uint64()
		if !ok {
			return nil, errors.New("expected unsigned integer number")
		}
		if bstr.EOL() {
			return append(l, [2]uint{uint(from), uint(from)}), nil
		}
		// Either this is a from-to range or another range should follow...
		switch ch, _ := bstr.Next(); ch {
		case '-':
			// a range, so get the end of the range and then add the range to
			// our list. If nothing else follows, then we're done.
			to, ok := bstr.Uint64()
			if !ok {
				return nil, errors.New("expected unsigned integer number")
			}
			if from > to {
				return nil, errors.New("invalid inverted range")
			}
			l = append(l, [2]uint{uint(from), uint(to)})
			if bstr.EOL() {
				return l, nil
			}
			// another CPU number (or range) is expected to follow, separated by
			// ",", so we check for a necessary comma. Then we start over with
			// the next CPU number or range.
			ch, _ = bstr.Next()
			if ch != ',' {
				return nil, errors.New("expected ','")
			}
		case ',':
			// a single CPU number, and more to follow; so add this single CPU
			// range and then rinse and repeat.
			l = append(l, [2]uint{uint(from), uint(from)})
		default:
			return nil, errors.New("expected '-' or ','")
		}
	}
}

// ReadList returns a list of logical CPUs read from a file, stripping a
// trailing newline, if any. If the file cannot be read or its contents are not
// valid, ReadList returns an error instead.
func ReadList(path string) (List, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return List{}, err
	}
	cpus, err := NewList(bytes.TrimSuffix(contents, []byte{'\n'}))
	if err != nil {
		return List{}, err
	}
	return cpus, nil
}

// Contains reports whether cpu is in this CPU list.
func (l List) Contains(cpu uint) bool {
	for _, span := range l {
		if (span[0] <= cpu) && (cpu <= span[1]) {
			return true
		}
	}
	return false
}

// Count returns the number of CPUs in this list.
func (l List) Count() uint {
	count := uint(0)
	for _, span := range l {
		count += span[1] - span[0] + 1
	}
	return count
}

// Equal returns true if both CPU lists are either nil or empty, or contain the
// same CPUs. The lists must be in canonical form.
func (l List) Equal(another List) bool {
	// since the range array elements are also comparable, we can simply pass
	// the job onto slices.Equal; cheap win.
	return slices.Equal(l, another)
}

// Set returns the CPU Set corresponding with this list.
func (l List) Set() Set {
	if len(l) == 0 {
		return Set{}
	}
	// Do last range first to allocate only once.
	s := Set{}
	for i := range l {
		r := l[len(l)-i-1]
		s.addRange(r[0], r[1])
	}
	return s
}

// IsOverlapping returns true if this List overlaps with another List.
//
// Both lists must be in canonical form where all ranges are ordered from lowest
// to highest and never overlap within the same list.
func (l List) IsOverlapping(another List) bool {
	// We assume canonical list form here, that is, all ranges within a list are
	// ordered from lowest to highest and never overlapping within a list.
	r2idx := 0
	for _, r1 := range l {
		for {
			// If we're exhausted our second range list to compare with, we're
			// done: there can't be any overlap.
			if r2idx >= len(another) {
				return false
			}
			// We're positively done if the current first range and the current
			// second range overlap.
			if r1[1] >= another[r2idx][0] && r1[0] <= another[r2idx][1] {
				return true
			}
			// When the current range from the second list now is beyond the
			// current range from the first list we need to advance to the next
			// range from that first list and then rinse and repeat.
			if another[r2idx][0] > r1[1] {
				break
			}
			// Process ranges from the second list while we've yet to catch up
			// to the current first list range.
			r2idx++
		}
	}
	return false
}

// Overlap returns the overlap of this List with another List as a new List. If
// the range lists are not overlapping, then an empty new List is returned.
func (l List) Overlap(another List) List {
	overlaps := List{}
	r2idx := 0
	for _, r1 := range l {
		for {
			// If we're exhausted our second range list to compare with, we're
			// done: there can't be any more overlap.
			if r2idx >= len(another) {
				return overlaps
			}
			// If we have overlap, then add the range where the lists overlap to
			// the result. In contrast to just detecting an overlap we then
			// carry on, as there might be more overlaps in the store for us.
			if r1[1] >= another[r2idx][0] && r1[0] <= another[r2idx][1] {
				from := max(r1[0], another[r2idx][0])
				to := min(r1[1], another[r2idx][1])
				overlaps = append(overlaps, [2]uint{from, to})
			}
			// Depending on whether the second ranges end lies beyond the first
			// ranges end we either need to move on to the next first range, or
			// next second range, respectively.
			if another[r2idx][1] > r1[1] {
				break
			}
			r2idx++
		}
	}
	return overlaps
}

// Add returns a copy of this List with cpu added; if the cpu is already in the
// List, then this List is returned.
func (l List) Add(cpu uint) List {
	// Find the insertion point where the CPU number should be inserted, unless
	// it is already covered.
	idx, ok := slices.BinarySearchFunc(l, cpu, locateRange)
	if ok {
		return l
	}
	// Determine any merging that might be necessary; ensure not to underflow
	// CPU numbers.
	mergePrev := idx > 0 && l[idx-1][1]+1 == cpu
	mergeNext := idx < len(l) && cpu+1 == l[idx][0]
	switch {
	case mergePrev && mergeNext:
		return slices.Replace(slices.Clone(l), idx-1, idx+1,
			[2]uint{l[idx-1][0], l[idx][1]})
	case mergePrev:
		list := slices.Clone(l)
		list[idx-1][1] = cpu
		return list
	case mergeNext:
		list := slices.Clone(l)
		list[idx][0] = cpu
		return list
	default:
		return slices.Insert(slices.Clone(l), idx,
			[2]uint{cpu, cpu})
	}
}

// Remove returns a copy of this List with cpu removed; if the cpu isn't in the
// list, then this List is returned.
func (l List) Remove(cpu uint) List {
	// Find the range containing the CPU.
	idx, ok := slices.BinarySearchFunc(l, cpu, locateRange)
	if !ok {
		return l
	}
	from, to := l[idx][0], l[idx][1]
	switch {
	case from == to:
		// Remove the entire range.
		return slices.Delete(slices.Clone(l), idx, idx+1)
	case cpu == from:
		// Shrink the range from the beginning.
		list := slices.Clone(l)
		list[idx][0]++
		return list
	case cpu == to:
		// Shrink the range from the end.
		list := slices.Clone(l)
		list[idx][1]--
		return list
	default:
		// Split the range around the removed CPU.
		list := slices.Clone(l)
		list[idx][1] = cpu - 1
		return slices.Insert(list, idx+1, [2]uint{cpu + 1, to})
	}
}

func locateRange(r [2]uint, cpu uint) int {
	switch {
	case cpu < r[0]:
		return 1
	case cpu > r[1]:
		return -1
	default:
		return 0
	}
}

// AddRange returns a copy of this List with the cpu range added; if the cpu
// range is already in the list, the List is returned.
func (l List) AddRange(from, to uint) List {
	if from > to {
		panic(fmt.Sprintf("invalid range %d-%d", from, to))
	}
	// Find the first range that overlaps or is adjacent.
	idx, _ := slices.BinarySearchFunc(l, from, locateRangeEnd)
	// Now extend the range to include all overlapping or adjacent ranges as
	// needed. As usual, make sure not to underflow (unsigned) cpu numbers.
	endIdx := idx
	for endIdx < len(l) && l[endIdx][0] <= to+1 {
		from = min(from, l[endIdx][0])
		to = max(to, l[endIdx][1])
		endIdx++
	}
	// Finally, replace all merged ranges with the resulting range.
	return slices.Replace(slices.Clone(l), idx, endIdx, [2]uint{from, to})
}

func locateRangeEnd(r [2]uint, cpu uint) int {
	if r[1]+1 < cpu {
		return -1
	}
	if r[1] >= cpu {
		return 1
	}
	return 0
}

// RemoveRange returns a copy of this List with the cpu range removed.
func (l List) RemoveRange(from, to uint) List {
	if from > to {
		panic(fmt.Sprintf("invalid range %d-%d", from, to))
	}
	// Find the first range that overlaps the range being removed.
	idx, _ := slices.BinarySearchFunc(l, from, locateFirstOverlappingRange)
	// Find the first range that starts after the removal range.
	endIdx := idx
	for endIdx < len(l) && l[endIdx][0] <= to {
		endIdx++
	}
	if idx == endIdx {
		return l
	}

	// Collect any surviving fragments of the affected ranges; there can be at
	// most two of these fragments.
	remaining := make(List, 0, 2)
	if l[idx][0] < from {
		remaining = append(remaining, [2]uint{l[idx][0], from - 1})
	}
	if l[endIdx-1][1] > to {
		remaining = append(remaining, [2]uint{to + 1, l[endIdx-1][1]})
	}
	// Replace the affected ranges with their surviving fragments.
	return slices.Replace(slices.Clone(l), idx, endIdx, remaining...)
}

func locateFirstOverlappingRange(r [2]uint, cpu uint) int {
	if r[1] < cpu {
		return -1
	}
	return 1
}

// RemoveLowestOk removes the lowest CPU from the List and returns its CPU
// number together with a new List containing the remaining CPUs and “ok” true.
// If the List is empty, then RemoveLowestOk returns “ok” false.
//
// The RemoveLowest operation is useful to pick individual and available
// (“online”) CPUs after first getting the List of CPU affinities for a
// task/process.
func (l List) RemoveLowestOk() (cpu uint, remaining List, ok bool) {
	if len(l) == 0 {
		return 0, nil, false
	}
	lowestRange := l[0]
	if lowestRange[0] < lowestRange[1] {
		// There will still be CPUs in the lowest range after we've removed the
		// CPU at the beginning of the range...
		cpu = lowestRange[0]
		return cpu, append(List{[2]uint{cpu + 1, lowestRange[1]}}, l[1:]...), true
	}
	// We've exhausted the lowest range after we've removed the last CPU from
	// that range, so we return the remaining ranges, throwing away the now
	// empty lowest range...
	return lowestRange[0], slices.Clone(l[1:]), true
}

// MustRemoveLowest removes and returns the lowest CPU from the List together
// with a new List containing the remaining CPUs. It panics if the List is
// empty.
func (l List) MustRemoveLowest() (cpu uint, remaining List) {
	cpu, remaining, ok := l.RemoveLowestOk()
	if !ok {
		panic("MustRemoveLowest: empty CPU List")
	}
	return cpu, remaining
}

// All iterates over all logical CPUs in this list.
func (l List) All() iter.Seq[uint] {
	return func(yield func(uint) bool) {
		for _, r := range l {
			for cpu := r[0]; cpu <= r[1]; cpu++ {
				if !yield(cpu) {
					return
				}
			}
		}
	}
}

// AllRanges iterates over all logical CPU ranges in this list.
func (l List) AllRanges() iter.Seq[[2]uint] {
	return func(yield func([2]uint) bool) {
		for _, r := range l {
			if !yield(r) {
				return
			}
		}
	}
}
