package async

// Tag represents a unique identifier for an asynchronous operation.
type Tag any

type tags struct {
	values [4]Tag
	count  byte
	large  map[Tag]struct{}
}

func (t *tags) clear() {
	t.values = [4]Tag{}
	t.count = 0
	clear(t.large)
}

func (t *tags) include(tag Tag) bool {
	for i := range t.values[:t.count] {
		if t.values[i] == tag {
			return false
		}
	}
	if _, ok := t.large[tag]; ok {
		return false
	}

	if int(t.count) < len(t.values) {
		t.values[t.count] = tag
		t.count++
	} else {
		if t.large == nil {
			t.large = make(map[Tag]struct{})
		}
		t.large[tag] = struct{}{}
	}

	return true
}
