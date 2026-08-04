package analyzers

func DefaultConfigs() []Config {
	return []Config{
		{
			ID:   "bs240e-1",
			Name: "BS240E Chemistry",
			Type: BS240E,
			Port: 5001,
		},
		{
			ID:   "bc760-1",
			Name: "BC760 Hematology",
			Type: BC760,
			Port: 5002,
		},
		{
			ID:   "bs600m-1",
			Name: "BS600M Chemistry",
			Type: BS600M,
			Port: 5003,
		},
	}
}
