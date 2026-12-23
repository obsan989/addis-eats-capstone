package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{
				ID:          "d1",
				Name:        "Doro Wat",
				PriceSantim: 18500,
				IsFasting:   false,
			},
			{
				ID:          "d2",
				Name:        "Shiro",
				PriceSantim: 12000,
				IsFasting:   true,
			},
			{
				ID:          "d3",
				Name:        "Tibs",
				PriceSantim: 24000,
				IsFasting:   false,
			},
			{
				ID:          "d4",
				Name:        "Injera Basket",
				PriceSantim: 4500,
				IsFasting:   true,
			},
			{
				ID:          "d5",
				Name:        "Misir Wat",
				PriceSantim: 11000,
				IsFasting:   true,
			},
			{
				ID:          "d6",
				Name:        "Kitfo",
				PriceSantim: 28000,
				IsFasting:   false,
			},
			{
				ID:          "d7",
				Name:        "Gomen",
				PriceSantim: 9000,
				IsFasting:   true,
			},
			{
				ID:          "d8",
				Name:        "Firfir",
				PriceSantim: 14000,
				IsFasting:   false,
			},
		},
	}
}

func (s *MemoryStore) All() ([]Dish, error) {
	dishes := make([]Dish, len(s.dishes))
	copy(dishes, s.dishes)

	return dishes, nil
}

func (s *MemoryStore) ByID(id string) (Dish, error) {
	for _, dish := range s.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}
