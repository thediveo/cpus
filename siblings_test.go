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

func siblists(s ...string) SiblingLists {
	GinkgoHelper()
	var ls []List
	for _, s := range s {
		ls = append(ls, Successful(NewList([]byte(s))))
	}
	return ls
}

func newlist(s string) List {
	GinkgoHelper()
	return Successful(NewList([]byte(s)))
}

var _ = Describe("cpu siblings", func() {

	Context("thread siblings", func() {

		DescribeTable("returns siblings without permutations",
			func(sysfsroot string, sl SiblingLists) {
				Expect(threadSiblings(sysfsroot)).To(
					ConsistOf(sl))
			},
			Entry(nil, "./_testdata/threadsiblings/unthreaded", siblists("0", "1")),
			Entry(nil, "./_testdata/threadsiblings/grouped", siblists("0,2,4", "1,3,5")),
			Entry(nil, "./_testdata/threadsiblings/pairs", siblists("0-1", "2-3")),
		)

		DescribeTable("restricts sibling lists",
			func(sl SiblingLists, allowed List, expected SiblingLists) {
				Expect(sl.Restrict(allowed)).To(Equal(expected))
			},
			Entry(nil, siblists("0", "1"), newlist("1-31"),
				siblists("1")),
			Entry(nil, siblists("0,2,4", "1,3,5"), newlist("1-5"),
				siblists("1,3,5", "2,4")),
		)

		It("returns cpus even if not siblings", func() {
			Expect(ThreadSiblings()).NotTo(BeEmpty())
		})

	})

})
