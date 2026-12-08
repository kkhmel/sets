// Copyright (c) 2026 kkhmel
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package benchmark

import (
	"testing"

	"github.com/kkhmel/sets"
)

func BenchmarkSubset_equal(b *testing.B) {
	superset := NewRandSet(Size1K)
	subset := sets.Clone(superset)
	for b.Loop() {
		sets.Subset(subset, superset)
	}
}

func BenchmarkSubset_disjoint(b *testing.B) {
	superset := NewRandSet(Size1K)
	subset := sets.Map(superset, func(e int) int { return -e })
	for b.Loop() {
		sets.Subset(subset, superset)
	}
}

func BenchmarkSubset_properSuperset(b *testing.B) {
	superset := NewRandSet(Size1K)
	subset := sets.Clone(superset)
	sets.Insert(subset, -1)
	for b.Loop() {
		sets.Subset(subset, superset)
	}
}
