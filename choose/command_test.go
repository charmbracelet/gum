package choose

import "testing"

func TestChoosePagination(t *testing.T) {
	for _, tt := range []struct {
		height, perPage, pages, page int
	}{
		{0, 1, 5, 4},
		{-1, 1, 5, 4},
		{1, 1, 5, 4},
		{2, 2, 3, 2},
		{10, 10, 1, 0},
	} {
		pager := newPaginator(tt.height, 5, 4)
		if pager.PerPage != tt.perPage || pager.TotalPages != tt.pages || pager.Page != tt.page {
			t.Errorf("height %d: got per page %d, pages %d, page %d; want %d, %d, %d",
				tt.height, pager.PerPage, pager.TotalPages, pager.Page, tt.perPage, tt.pages, tt.page)
		}
	}
}
