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
	"path/filepath"
)

const sysDevicesSystemCPU = "sys/devices/system/cpu"

// Online returns the List of logical CPUs that are currently online. In case of
// any errors when the online CPUs cannot be determined, it returns an empty CPU
// list; but it never returns a nil List.
//
// For background information, see also [How CPU topology info is exported via
// sysfs] in the Linux kernel documentation.
//
// [How CPU topology info is exported via sysfs]: https://www.kernel.org/doc/html/latest/admin-guide/cputopology.html
func Online() List {
	return online("/")
}

func online(sysfsroot string) List {
	cpus, _ := ReadList(filepath.Join(sysfsroot, sysDevicesSystemCPU+"/online"))
	return cpus
}

// Offline returns the list of currently offline logical CPUs. In case of any
// errors when the offline CPUs cannot be determined, it returns an empty CPU
// list; but it never returns a nil List.
func Offline() List {
	return offline("/")
}

func offline(sysfsroot string) List {
	cpus, _ := ReadList(filepath.Join(sysfsroot, sysDevicesSystemCPU+"/offline"))
	return cpus
}

// Present returns the list of present logical CPUs. In case of any errors when
// the present CPUs cannot be determined, it returns an empty CPU list; but it
// never returns a nil List.
func Present() List {
	return present("/")
}

func present(sysfsroot string) List {
	cpus, _ := ReadList(filepath.Join(sysfsroot, sysDevicesSystemCPU+"/present"))
	return cpus
}

// Possible returns the list of possible logical CPUs. In case of any errors
// when the possible CPUs cannot be determined, it returns an empty CPU list;
// but it never returns a nil List.
func Possible() List {
	return possible("/")
}

func possible(sysfsroot string) List {
	cpus, _ := ReadList(filepath.Join(sysfsroot, sysDevicesSystemCPU+"/possible"))
	return cpus
}
