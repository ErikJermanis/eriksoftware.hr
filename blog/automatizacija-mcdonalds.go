package blog

var mcdonaldsAutomationHeadings = []Heading{
	{ID: "sto-je-automatizacija", Title: "A što je uopće automatizacija?"},
	{ID: "moze-li-se-mcdonalds-automatizirati", Title: "Može li se McDonalds automatizirati?"},
	{ID: "mcdonalds-vec-je-automatiziran", Title: "McDonalds već je automatiziran i to puno više nego što se čini"},
	{ID: "zasto-ne-korak-dalje", Title: "Zašto ne ići korak dalje?"},
	{ID: "sto-mozemo-nauciti", Title: "Što iz ovoga možemo naučiti?"},
}

func McDonaldsAutomationPost() Post {
	return Post{
		Slug:        "automatizacija-mcdonalds",
		Title:       "Što možemo naučiti o automatizaciji od McDonaldsa",
		Description: "Zašto McDonalds automatizira jednostavne, jeftine i pouzdane dijelove kuhinje, a ne cijelu kuhinju, i što nam to govori o automatizaciji poslovanja.",
		PublishedAt: "2026-11-22T17:35:33+01:00",
		Status:      Published,
		Topics:      []string{"Automatizacija", "Poslovni procesi"},
		// Original illustration; no McDonald's logos or trade dress.
		Hero: Image{
			Src: "/assets/blog/automatizacija-mcdonalds/hero.jpg", Alt: "Ilustracija burgera po slojevima uz zupčanik kao simbol automatizacije",
			Width: 2000, Height: 800,
			Variants: []Source{
				{Src: "/assets/blog/automatizacija-mcdonalds/hero-800.jpg", Width: 800, Height: 320},
				{Src: "/assets/blog/automatizacija-mcdonalds/hero-1200.jpg", Width: 1200, Height: 480},
			},
		},
		Social: Image{
			Src: "/assets/blog/automatizacija-mcdonalds/social.jpg", Alt: "Burger i zupčanik — što možemo naučiti o automatizaciji od McDonaldsa",
			Width: 1200, Height: 630,
		},
		Headings: mcdonaldsAutomationHeadings,
		Body:     mcdonaldsAutomationBody(),
	}
}
