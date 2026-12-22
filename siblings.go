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
	"bytes"
	"cmp"
	"path/filepath"
	"slices"

	"github.com/thediveo/faf"
)

// SiblingLists is a list of sibling cpu lists.
type SiblingLists []List

// ThreadSiblings returns a list of sibling CPU lists. Each List in this list
// describes the thread siblings sharing execution resources between each other.
//
// For instance, the sibling information can be used to dedicate logical CPUs to
// only specific tasks, reducing side effects by moving other processes and
// tasks off these CPUs and taking siblings offline or at least mostly idle.
func ThreadSiblings() SiblingLists {
	return threadSiblings("/")
}

func threadSiblings(sysfsroot string) SiblingLists {
	// The final list of siblings (that is, sibling lists), without any
	// permutations.
	var siblings []List
	// Set of cpus we've already dealt with.
	seen := Set{}
	cpuspath := filepath.Join(sysfsroot, sysDevicesSystemCPU)
	var buffer []byte
	for direntry := range faf.ReadDir(cpuspath) {
		// Quick and cheap checks to skip entries that are not remotely
		// interesting...
		if !direntry.IsDir() {
			continue
		}
		if len(direntry.Name) < 4 || !bytes.HasPrefix(direntry.Name, []byte("cpu")) {
			continue
		}
		if (direntry.Name[3] < '0') || (direntry.Name[3] > '9') {
			continue
		}
		buffer, ok := faf.ReadFile(cpuspath+"/"+string(direntry.Name)+"/topology/thread_siblings_list", buffer)
		if !ok {
			continue
		}
		sibs, err := NewList(bytes.TrimSuffix(buffer, []byte("\n")))
		if err != nil || len(sibs) == 0 {
			continue
		}
		// nota bene: the list of siblings is in canonical form, with the lowest
		// logical cpu first, and including this cpu in the list. So we'll
		// quickly notice permutations on the first sibling, no need to then
		// look any further.
		cpu := sibs[0][0]
		if seen.IsSet(cpu) {
			continue
		}
		seen = seen.AddRange(cpu, cpu)
		siblings = append(siblings, sibs)
	}
	return siblings
}

// Restrict returns a new list of siblings that is restricted to the passed
// allowed logical cpus.
func (s SiblingLists) Restrict(cpus List) SiblingLists {
	sibs := make(SiblingLists, 0, len(s))
	for _, siblings := range s {
		clipped := siblings.Overlap(cpus)
		if len(clipped) == 0 {
			continue
		}
		sibs = append(sibs, clipped)
	}
	// The resulting list is guaranteed to contain only elements with at least
	// one range, so in order to normalize it, we sort by the first (and lowest)
	// logical cpu in a sibling list.
	slices.SortFunc(sibs, func(a, b List) int {
		return cmp.Compare(a[0][0], b[0][0])
	})
	return sibs
}
