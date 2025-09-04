package arraylist_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/zchrykng/gods/lists/arraylist"
)

func TestListSerialization(t *testing.T) {
	list := arraylist.New[string]()
	list.Add("a", "b", "c")

	var err error
	assert := func() {
		if actualValue, expectedValue := list.Values(), []string{"a", "b", "c"}; !slices.Equal(actualValue, expectedValue) {
			t.Errorf("Got %v expected %v", actualValue, expectedValue)
		}
		if actualValue, expectedValue := list.Size(), 3; actualValue != expectedValue {
			t.Errorf("Got %v expected %v", actualValue, expectedValue)
		}
		if err != nil {
			t.Errorf("Got error %v", err)
		}
	}

	assert()

	bytes, err := list.ToJSON()
	assert()

	err = list.FromJSON(bytes)
	assert()

	_, err = json.Marshal([]any{"a", "b", "c", list})
	if err != nil {
		t.Errorf("Got error %v", err)
	}

	err = json.Unmarshal([]byte(`["a","b","c"]`), &list)
	if err != nil {
		t.Errorf("Got error %v", err)
	}
	assert()
}
