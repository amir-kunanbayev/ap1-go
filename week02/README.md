# Week 2 - Book Catalog

The slice keeps the books in the order they were added.
The map stores the position of each book by ID, so renaming a book only changes the slice.
After a removal, the catalog updates the positions of the books that moved.

For 100,000 books, Catalog usually finds a book faster because it looks up the ID in a map.
SliceCatalog checks books one by one and has to check all 100,000 if the ID is missing.