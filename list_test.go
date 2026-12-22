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
	"slices"

	. "github.com/onsi/ginkgo/v2/dsl/core"
	. "github.com/onsi/ginkgo/v2/dsl/table"
	. "github.com/onsi/gomega"
	. "github.com/thediveo/success"
)

var _ = Describe("cpu lists", func() {

	DescribeTable("generating textual representations",
		func(list List, expected string) {
			Expect(list.String()).To(Equal(expected))
		},
		Entry(nil, List{{1, 1}, {2, 42}, {666, 666}}, "1,2-42,666"),
		Entry(nil, List{{2, 42}}, "2-42"),
		Entry(nil, List{{2, 42}, {777, 778}}, "2-42,777-778"),
	)

	When("parsing lists from text", func() {

		It("returns nothing from nothing", func() {
			Expect(NewList([]byte(""))).To(Equal(List{}))
		})

		It("returns a single cpu", func() {
			Expect(NewList([]byte("42"))).To(Equal(List{[2]uint{42, 42}}))
		})

		It("returns a single range", func() {
			Expect(NewList([]byte("42-666"))).To(Equal(List{[2]uint{42, 666}}))
		})

		It("returns multiple individual CPUs", func() {
			Expect(NewList([]byte("42,666"))).To(Equal(List{[2]uint{42, 42}, [2]uint{666, 666}}))
		})

		It("altogether", func() {
			Expect(NewList([]byte("1-42,666,1000-1001"))).To(
				Equal(List{[2]uint{1, 42}, [2]uint{666, 666}, [2]uint{1000, 1001}}))
		})

		DescribeTable("parsing errors",
			func(s string, msg string) {
				Expect(NewList([]byte(s))).Error().To(MatchError(msg))
			},
			Entry(nil, "abc", "expected unsigned integer number"),
			Entry(nil, "0abc", "expected '-' or ','"),
			Entry(nil, "42-", "expected unsigned integer number"),
			Entry(nil, "1-z", "expected unsigned integer number"),
			Entry(nil, "0-0abc", "expected ','"),
			Entry(nil, "666-42", "invalid inverted range"),
		)

	})

	It("converts a list into a set", func() {
		Expect(List{}.Set().String()).To(BeEmpty())
		Expect(Successful(NewList([]byte("3,5,666"))).Set().String()).To(Equal("3,5,666"))
	})

	DescribeTable("counting CPUs in a list",
		func(cpus string, expected int) {
			l := Successful(NewList([]byte(cpus)))
			Expect(l.Count()).To(Equal(uint(expected)))
		},
		Entry(nil, "1-3", 3),
		Entry(nil, "1,3", 2),
		Entry(nil, "1-3,5,7,9-12", 9),
	)

	DescribeTable("testing for specific cpu in a list",
		func(cpu int, expected bool) {
			l := Successful(NewList([]byte("1,3,12-99")))
			Expect(l.Contains(uint(cpu))).To(Equal(expected))
		},
		Entry(nil, 0, false),
		Entry(nil, 2, false),
		Entry(nil, 100, false),
		Entry(nil, 1, true),
		Entry(nil, 12, true),
		Entry(nil, 50, true),
		Entry(nil, 99, true),
	)

	DescribeTable("comparing CPU lists for equality",
		func(cpusA, cpusB string, expected bool) {
			lA := Successful(NewList([]byte(cpusA)))
			lB := Successful(NewList([]byte(cpusB)))
			Expect(lA.Equal(lB)).To(Equal(expected))
		},
		Entry(nil, "", "", true),
		Entry(nil, "1", "", false),
		Entry(nil, "1-3", "1-5", false),
		Entry(nil, "1,3,5-7", "1,3,5-7", true),
	)

	DescribeTable("testing for overlaps",
		func(l1, l2 string, overlapping bool) {
			Expect(Successful(NewList([]byte(l1))).
				IsOverlapping(Successful(NewList([]byte(l2))))).To(Equal(overlapping))
		},
		Entry(nil, "", "", false),
		Entry(nil, "1", "5", false),
		Entry(nil, "1-2", "5-7", false),
		Entry(nil, "5-7", "1-2", false),
		Entry(nil, "1,7,19", "3-5,6-8", true),
		Entry(nil, "3-5,6-8", "1,7,19", true),
		Entry(nil, "7", "1-3,5-999", true),
		Entry(nil, "1-3,5-999", "7", true),
	)

	DescribeTable("calculating overlap",
		func(l1, l2 string, overlap string) {
			Expect(Successful(NewList([]byte(l1))).Overlap(
				Successful(NewList([]byte(l2)))).String()).To(Equal(overlap))
		},
		Entry(nil, "", "", ""),
		Entry(nil, "1-3", "", ""),
		Entry(nil, "", "5-7", ""),
		Entry(nil, "1-20", "19-33", "19-20"),
		Entry(nil, "1-20", "2-3,5-7,19-22", "2-3,5-7,19-20"),
		Entry(nil, "2-3,5-7,19-22", "1-20", "2-3,5-7,19-20"),
	)

	DescribeTable("adds a CPU",
		func(input string, cpu uint, expected string) {
			list := newlist(input)
			original := slices.Clone(list)
			result := list.Add(cpu)
			Expect(result).To(Equal(newlist(expected)))
			Expect(list).To(Equal(original))
		},
		Entry("adds to an empty list", "", uint(2), "2"),
		Entry("adds before the first range", "2-4,8-10", uint(0), "0,2-4,8-10"),
		Entry("adds after the last range", "2-4,8-10", uint(12), "2-4,8-10,12"),
		Entry("adds between ranges", "2-4,8-10", uint(6), "2-4,6,8-10"),
		Entry("extends the preceding range", "2-4,8-10", uint(5), "2-5,8-10"),
		Entry("extends the following range", "2-4,8-10", uint(7), "2-4,7-10"),
		Entry("merges adjacent ranges", "2-4,6-10", uint(5), "2-10"),
		Entry("does not add an existing CPU", "2-4,8-10", uint(3), "2-4,8-10"),
		Entry("does not add an existing range boundary", "2-4,8-10", uint(2), "2-4,8-10"),
	)

	DescribeTable("adds a CPU range",
		func(input string, from, to uint, expected string) {
			list := newlist(input)
			original := slices.Clone(list)
			result := list.AddRange(from, to)
			Expect(result).To(Equal(newlist(expected)))
			Expect(list).To(Equal(original))
		},
		Entry("adds to an empty list",
			"", uint(2), uint(4), "2-4"),
		Entry("adds before the first range",
			"5-8", uint(1), uint(3), "1-3,5-8"),
		Entry("adds after the last range",
			"1-3", uint(5), uint(8), "1-3,5-8"),
		Entry("adds between ranges",
			"1-3,8-10", uint(5), uint(6), "1-3,5-6,8-10"),
		Entry("extends the preceding range",
			"1-3,8-10", uint(3), uint(5), "1-5,8-10"),
		Entry("extends the following range",
			"1-3,8-10", uint(6), uint(9), "1-3,6-10"),
		Entry("merges adjacent ranges",
			"1-3,8-10", uint(4), uint(7), "1-10"),
		Entry("merges multiple ranges",
			"1-3,6-8,11-13", uint(2), uint(12), "1-13"),
		Entry("merges ranges contained in the added range",
			"3-4,7-8", uint(1), uint(10), "1-10"),
		Entry("adds a range already contained in an existing range",
			"1-10", uint(3), uint(7), "1-10"),
		Entry("adds an identical range",
			"1-10", uint(1), uint(10), "1-10"),
		Entry("adds a single CPU",
			"1-3,8-10", uint(5), uint(5), "1-3,5,8-10"),
	)

	It("panics for an inverted range in AddRange", func() {
		list := newlist("1-3,8-10")

		Expect(func() {
			list.AddRange(6, 5)
		}).To(PanicWith("invalid range 6-5"))
	})

	DescribeTable("removes a CPU",
		func(input string, cpu uint, expected string) {
			list := newlist(input)
			original := slices.Clone(list)
			result := list.Remove(cpu)
			Expect(result).To(Equal(newlist(expected)))
			Expect(list).To(Equal(original))
		},
		Entry("removes the only CPU",
			"5", uint(5), ""),
		Entry("removes the first range",
			"1,5-8", uint(1), "5-8"),
		Entry("removes the last range",
			"1-4,8", uint(8), "1-4"),
		Entry("removes an entire range",
			"1-3,5-7,9-11", uint(6), "1-3,5-5,7-7,9-11"),
		Entry("removes the first CPU of a range",
			"5-8", uint(5), "6-8"),
		Entry("removes the last CPU of a range",
			"5-8", uint(8), "5-7"),
		Entry("removes a CPU from the middle of a range",
			"5-8", uint(6), "5,7-8"),
		Entry("removes a CPU between ranges",
			"1-3,5-7", uint(4), "1-3,5-7"),
		Entry("removes a CPU before all ranges",
			"5-8", uint(1), "5-8"),
		Entry("removes a CPU after all ranges",
			"1-4", uint(8), "1-4"),
		Entry("removes a CPU from an empty list",
			"", uint(5), ""),
		Entry("removes a non-existing CPU from a list",
			"1-3", uint(5), "1-3"),
	)

	DescribeTable("removes a range",
		func(input string, from, to uint, expected string) {
			list := newlist(input)
			original := slices.Clone(list)
			result := list.RemoveRange(from, to)
			Expect(result).To(Equal(newlist(expected)))
			Expect(list).To(Equal(original))
		},
		Entry("removes from an empty list",
			"", uint(2), uint(4), ""),
		Entry("removes an entire range",
			"1-10", uint(1), uint(10), ""),
		Entry("removes a range from the beginning",
			"1-10", uint(1), uint(5), "6-10"),
		Entry("removes a range from the end",
			"1-10", uint(5), uint(10), "1-4"),
		Entry("removes a range from the middle",
			"1-10", uint(3), uint(7), "1-2,8-10"),
		Entry("removes a single CPU",
			"1-5", uint(3), uint(3), "1-2,4-5"),
		Entry("removes multiple complete ranges",
			"1-3,5-7,9-11", uint(3), uint(9), "1-2,10-11"),
		Entry("removes across multiple ranges",
			"1-3,8-10,15-20", uint(2), uint(16), "1,17-20"),
		Entry("trims multiple ranges at the beginning",
			"1-3,8-10,15-20", uint(2), uint(12), "1,15-20"),
		Entry("trims multiple ranges at the end",
			"1-3,8-10,15-20", uint(5), uint(17), "1-3,18-20"),
		Entry("does nothing before all ranges",
			"5-10", uint(1), uint(3), "5-10"),
		Entry("does nothing after all ranges",
			"1-5", uint(8), uint(10), "1-5"),
		Entry("does nothing between ranges",
			"1-3,8-10", uint(4), uint(7), "1-3,8-10"),
		Entry("does nothing for an already absent range",
			"1-3,8-10", uint(4), uint(5), "1-3,8-10"),
	)

	DescribeTable("removing CPUs",
		func(l string, cpu int, remainers string) {
			c, rem := Allright2R(Successful(NewList([]byte(l))).RemoveLowestOk())
			Expect(c).To(Equal(uint(cpu)))
			Expect(rem.String()).To(Equal(remainers))
		},
		Entry(nil, "1,3", 1, "3"),
		Entry(nil, "1-2", 1, "2"),
		Entry(nil, "1-3", 1, "2-3"),
		Entry(nil, "5", 5, ""),
	)

	It("doesn't modify the original List's slice elements", func() {
		orig := List{[2]uint{1, 3}, [2]uint{5, 6}}

		start := make(List, len(orig))
		copy(start, orig)
		cpu, remains, ok := start.RemoveLowestOk()
		Expect(ok).To(BeTrue())
		Expect(cpu).To(Equal(uint(1)))
		Expect(start).To(Equal(orig))
		Expect(remains[0]).To(Equal([2]uint{2, 3}))

		for _, cpuno := range []uint{2, 3, 5, 6} {
			cpu, remains, ok = remains.RemoveLowestOk()
			Expect(ok).To(BeTrue())
			Expect(cpu).To(Equal(cpuno))
		}
		Expect(remains).To(BeEmpty())
	})

	It("panics when there are no cpus to remove", func() {
		Expect(func() {
			_, _ = List{}.MustRemoveLowest()
		}).To(Panic())
	})

	When("iterating over lists", func() {

		It("yields nothing for nil and empty lists", func() {
			var l List
			Expect(slices.Collect(l.All())).To(BeEmpty())
			Expect(slices.Collect((List{}).All())).To(BeEmpty())

			Expect(slices.Collect(l.AllRanges())).To(BeEmpty())
			Expect(slices.Collect((List{}).AllRanges())).To(BeEmpty())
		})

		It("iterates all cpus", func() {
			const cpus = "1,42-43,666"
			s := Set{}
			for cpu := range Successful(NewList([]byte(cpus))).All() {
				s = s.AddRange(cpu, cpu)
			}
			Expect(s.String()).To(Equal(cpus))
		})

		It("iterates all cpus in ranges", func() {
			const cpus = "1,42-43,666"
			s := Set{}
			count := 0
			for cpurange := range Successful(NewList([]byte(cpus))).AllRanges() {
				s = s.AddRange(cpurange[0], cpurange[1])
				count++
			}
			Expect(count).To(Equal(3))
			Expect(s.String()).To(Equal(cpus))
		})

	})

})
