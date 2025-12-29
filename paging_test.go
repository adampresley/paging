package paging_test

import (
	"reflect"
	"testing"

	"github.com/adampresley/paging"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name         string
		page         int
		totalItems   int64
		itemsPerPage int
		want         paging.Paging
	}{
		{
			name:         "Expect 3 pages, no previous, has next",
			page:         1,
			totalItems:   30,
			itemsPerPage: 10,
			want: paging.Paging{
				Page:         1,
				TotalItems:   30,
				ItemsPerPage: 10,
				TotalPages:   3,
				HasNext:      true,
				NextPage:     2,
				HasPrevious:  false,
				PreviousPage: 1,
			},
		},
		{
			name:         "Expect 3 pages, no next, has previous",
			page:         3,
			totalItems:   30,
			itemsPerPage: 10,
			want: paging.Paging{
				Page:         3,
				TotalItems:   30,
				ItemsPerPage: 10,
				TotalPages:   3,
				HasNext:      false,
				NextPage:     3,
				HasPrevious:  true,
				PreviousPage: 2,
			},
		},
		{
			name:         "Expect 1 page, no next, no previous",
			page:         0,
			totalItems:   10,
			itemsPerPage: 10,
			want: paging.Paging{
				Page:         1,
				TotalItems:   10,
				ItemsPerPage: 10,
				TotalPages:   1,
				HasNext:      false,
				NextPage:     1,
				HasPrevious:  false,
				PreviousPage: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := paging.Calculate(tt.page, tt.totalItems, tt.itemsPerPage)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}
