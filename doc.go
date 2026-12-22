/*
Package cpus supports working with CPU lists and sets, as well as querying the
CPUs currently assigned to processes and tasks and pinning tasks and processes
to specific CPU sets. Additionally, package cpus provides discovering the CPU
“inventory”, such as CPUs currently [Online] or [Offline], the CPUs [Present]
and finally the [Possible] CPUs in a Linux host. Then, [ThreadSiblings]
retrieves CPU topology information in form of “thread sibling” CPUs, where these
siblings are separate logical CPUs but share core resources for execution (SMT
Simultaneous Multithreading, Hyper-Threading).

# List and Set

Logically, [List] and [Set] are equivalent, as they both represent sets of one
or more logical CPUs. Each logical CPU is identified by their 0-based CPU
number. The difference between List and Set lies in their internal
representations, mirroring different representation forms in the Linux syscalls
and procfs pseudo files.

  - [List] internally stores CPU numbers as ranges, such as 1-4, 8-15.
  - [Set] internally stores CPU numbers as bits in a bytestream, such as (hex)
    ff1e.

[List.Set] converts a List into its corresponding Set. In the opposite
direction, [Set.List] converts a Set into its equivalent List.

[Set] is not to be confused with other, generic set implementations, such as
map[K]struct types, but instead mirrors CPU sets in the Linux kernel APIs.
*/
package cpus
