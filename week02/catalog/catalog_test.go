package catalog

import (
	"errors"
	"testing"
)

func sampleCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := New()
	for _, b := range []Book{
		{ID: 42, Title: "Learning Go"},
		{ID: 7, Title: "Solaris"},
		{ID: 15, Title: "GO Basics"},
	} {
		if err := c.Add(b); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func TestDuplicateAndCopy(t *testing.T) {
	c := sampleCatalog(t)
	err := c.Add(Book{ID: 42, Title: "Duplicate"})
	if !errors.Is(err, ErrDuplicateID) || c.Len() != 3 {
		t.Fatalf("duplicate ID: length %d, error %v", c.Len(), err)
	}
	books := c.All()
	books[0].Title = "Edited outside"
	b, err := c.FindByID(42)
	if err != nil || b.Title != "Learning Go" {
		t.Fatalf("expected original title, got %v, %v", b, err)
	}
}

func TestMissingID(t *testing.T) {
	c := sampleCatalog(t)
	_, err := c.FindByID(99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("find: %v", err)
	}
	if err := c.Rename(99, "Missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("rename: %v", err)
	}
	if err := c.Remove(99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("remove: %v", err)
	}
	if c.Len() != 3 || c.All()[0].Title != "Learning Go" {
		t.Fatal("missing ID changed the catalog")
	}
}

func TestRenameAndSearch(t *testing.T) {
	c := sampleCatalog(t)
	if err := c.Rename(7, "Go in Action"); err != nil {
		t.Fatal(err)
	}
	b, err := c.FindByID(7)
	if err != nil || b.Title != "Go in Action" {
		t.Fatalf("rename: %v, %v", b, err)
	}
	hits := c.Search("gO")
	if len(hits) != 3 || hits[0].ID != 42 || hits[1].ID != 7 || hits[2].ID != 15 {
		t.Fatalf("wrong matches or order: %v", hits)
	}
	if len(c.Search("Solaris")) != 0 {
		t.Fatal("old title still matches")
	}
}

func TestRemoveMiddle(t *testing.T) {
	c := sampleCatalog(t)
	if err := c.Remove(7); err != nil {
		t.Fatal(err)
	}
	third, err := c.FindByID(15)
	if err != nil || third.Title != "GO Basics" {
		t.Fatalf("third book after removal: %v, %v", third, err)
	}
	if _, err := c.FindByID(7); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removed ID: %v", err)
	}
	books := c.All()
	if len(books) != 2 || books[0].ID != 42 || books[1].ID != 15 {
		t.Fatalf("remaining books: %v", books)
	}
	if err := c.Add(Book{ID: 7, Title: "New arrival"}); err != nil {
		t.Fatal(err)
	}
}

func TestFinders(t *testing.T) {
	c := sampleCatalog(t)
	for _, f := range []Finder{c, NewSliceCatalog(c.All())} {
		b, err := f.FindByID(7)
		if err != nil || b.Title != "Solaris" {
			t.Fatalf("%T: %v, %v", f, b, err)
		}
		if _, err := f.FindByID(99); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%T: %v", f, err)
		}
	}
}
