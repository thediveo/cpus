// Copyright 2026 Harald Albrecht.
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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/thediveo/success"
)

var _ = Describe("cpu inventories", func() {

	Context("online cpus", func() {

		It("returns an empty list when the online cpu list cannot be accessed", func() {
			Expect(online("_testdata/online")).To(Equal(List{}))
		})

		It("returns an empty list when the online cpu list is empty or broken", func() {
			Expect(online("_testdata/online/empty")).To(Equal(List{}))
			Expect(online("_testdata/online/broken")).To(Equal(List{}))
		})

		It("correctly reads the online cpu list", func() {
			Expect(online("_testdata/online/1,3-42")).To(
				Equal(Successful(NewList([]byte("1,3-42")))))
		})

		It("fetches the system's online cpu list", func() {
			Expect(Online()).NotTo(BeEmpty())
		})

	})

	Context("offline cpus", func() {

		It("returns an empty list when the offline cpu list cannot be accessed", func() {
			Expect(offline("_testdata/online")).To(Equal(List{}))
		})

		It("correctly reads the offline cpu list", func() {
			Expect(offline("_testdata/offline")).To(
				Equal(Successful(NewList([]byte("666")))))
		})

	})

	Context("possible cpus", func() {

		It("returns an empty list when the possible cpu list cannot be accessed", func() {
			Expect(possible("_testdata/online")).To(Equal(List{}))
		})

		It("correctly reads the possible cpu list", func() {
			Expect(possible("_testdata/possible")).To(
				Equal(Successful(NewList([]byte("1,3-42,666")))))
		})

	})

	Context("present cpus", func() {

		It("returns an empty list when the present cpu list cannot be accessed", func() {
			Expect(present("_testdata/online")).To(Equal(List{}))
		})

		It("correctly reads the present cpu list", func() {
			Expect(present("_testdata/present")).To(
				Equal(Successful(NewList([]byte("3-42,666")))))
		})

	})

	It("returns consistent information", func() {
		online := Online()
		offline := Offline()
		Expect(online.IsOverlapping(offline)).To(BeFalse())

		all := online.Set()
		for r := range offline.AllRanges() {
			all = all.AddRange(r[0], r[1])
		}
		Expect(Present().Equal(all.List())).To(BeTrue())

		Expect(Possible().Overlap(all.List())).To(HaveLen(BeNumerically(">", 0)))
	})

})
