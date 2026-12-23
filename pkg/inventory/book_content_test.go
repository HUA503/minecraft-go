package inventory

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestLecternBookPagesReadsWritableAndWrittenComponents(t *testing.T) {
	content := nbt.NewCompound()
	pages := &nbt.ListTag{ElementType: nbt.TagString, Elements: []nbt.Tag{
		&nbt.StringTag{Value: `{"text":"Page one","extra":[{"text":"!"}]}`},
		&nbt.StringTag{Value: "第二页\n第二行"},
	}}
	content.Put("pages", pages)
	components := nbt.NewCompound()
	components.Put("minecraft:written_book_content", content)
	got := LecternBookPages(ItemStack{ItemID: ItemWrittenBook, Count: 1, Components: components})
	want := []string{"Page one!", "第二页\n第二行"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages=%q, want %q", got, want)
	}
}

func TestWrapBookPagePreservesParagraphsAndSplitsLongLines(t *testing.T) {
	got := WrapBookPage("AB中\nCD", 16, 1)
	want := []string{"AB", "中", "CD"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wrapped=%q, want %q", got, want)
	}
}
