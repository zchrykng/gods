// Copyright (c) 2015, Emir Pasic. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package utils_test

import (
	"testing"
	"time"

	"github.com/zchrykng/gods/utils"
)

func TestTimeComparator(t *testing.T) {

	now := time.Now()

	tests := []struct {
		a        time.Time
		b        time.Time
		expected int
	}{
		{now, now, 0},
		{now.Add(24 * 7 * 2 * time.Hour), now, 1},
		{now, now.Add(24 * 7 * 2 * time.Hour), -1},
	}

	for _, test := range tests {
		actual := utils.TimeComparator(test.a, test.b)
		expected := test.expected
		if actual != expected {
			t.Errorf("Got %v expected %v", actual, expected)
		}
	}
}
