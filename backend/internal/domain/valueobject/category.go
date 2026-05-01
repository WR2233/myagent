package valueobject

import "errors"

type CategoryType string

const (
	CategoryFood          CategoryType = "food"
	CategoryTransport     CategoryType = "transport"
	CategoryUtility       CategoryType = "utility"
	CategoryEntertainment CategoryType = "entertainment"
	CategoryOther         CategoryType = "other"
)

type Category struct {
	value CategoryType
}

func NewCategory(s string) (Category, error) {
	switch CategoryType(s) {
	case CategoryFood, CategoryTransport, CategoryUtility, CategoryEntertainment, CategoryOther:
		return Category{value: CategoryType(s)}, nil
	default:
		return Category{}, errors.New("unknown category: " + s)
	}
}

func (c Category) String() string { return string(c.value) }
