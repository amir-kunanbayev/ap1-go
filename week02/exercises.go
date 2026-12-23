package main

import (
	"fmt"

	"catalogapp/catalog"
)

type Member struct {
	ID          int
	Name, Email string
}

func basic(books []catalog.Book) {
	fmt.Println("\nBasic")

	first := Member{
		ID:    1,
		Name:  "Aigerim",
		Email: "aigerim@example.com",
	}

	var second Member

	second.ID = 2
	second.Name = "Daniyar"
	second.Email = "daniyar@example.com"

	fmt.Printf("B1  %+v\n    %+v\n", first, second)

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println("B2  len and cap for s, t, u:", len(s), cap(s), len(t), cap(t), len(u), cap(u))

	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		fmt.Printf("B3  %s: ", name)

		switch {
		case !ok:
			fmt.Println("no such student")
		case score == 0:
			fmt.Println("score 0 (present)")
		default:
			fmt.Println("score", score)
		}
	}

	counts := make(map[int]int)

	for _, b := range books {
		counts[b.Year]++
	}

	fmt.Println("B4  books from 2022:", counts[2022])
}

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	groups := make(map[string][]catalog.Book)

	for _, b := range books {
		groups[b.Author] = append(groups[b.Author], b)
	}

	return groups
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func intermediate(books []catalog.Book) {
	fmt.Println("\nIntermediate")

	sh := Shelf{}
	sh.Add("Go")

	fmt.Println("I1  books on shelf:", len(sh.titles))

	groups := byAuthor(books)

	fmt.Println("I2  titles by Alex Edwards:")

	for _, b := range groups["Alex Edwards"] {
		fmt.Println("   ", b.Title)
	}

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)

	fmt.Println("I3  nums:", nums)

	fmt.Print("I4  emptyFinder: ")
	show(emptyFinder{}, 7)
}

func advanced(c *catalog.Catalog) {
	fmt.Println("\nAdvanced")

	if err := c.Rename(1, "Go Basics"); err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Print("A1  after rename: ")
	show(c, 1)

	fmt.Println("A2  search for \"lEt'S\":")

	for _, b := range c.Search("lEt'S") {
		fmt.Println("   ", b)
	}

	if err := c.Remove(2); err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Print("A3  removed the middle book: ")
	show(c, 2)

	fmt.Print("    third book after removal: ")
	show(c, 3)

	linear := catalog.NewSliceCatalog(c.All())

	fmt.Print("A4  SliceCatalog: ")
	show(linear, 3)
}
