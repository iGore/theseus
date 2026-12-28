package installed

import (
	"reflect"
	"testing"
)

func TestCoordinator(t *testing.T) {
	for _, items := range [][]string{{"p", "q"}, {"q", "p"}, {}} {
		c := NewCoordinator()
		for _, s := range items {
			c.Complete(s)
		}
		if got := c.Values(); !reflect.DeepEqual(got, items) {
			t.Fatal(got, items)
		}
	}
}
func TestCompleteOnce(t *testing.T) {
	count := 0
	fn := CompleteOnce(func() { count++ })
	fn()
	fn()
	if count != 1 {
		t.Fatal(count)
	}
}
func TestCoordinatorValuesCopy(t *testing.T) {
	c := NewCoordinator()
	c.Complete("p")
	c.Complete("q")
	v := c.Values()
	v[0] = "changed"
	if got := c.Values(); !reflect.DeepEqual(got, []string{"p", "q"}) {
		t.Fatal(got)
	}
}
