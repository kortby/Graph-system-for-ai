package portfolio

var (
	streets    = []string{"Alder", "Birch", "Cedar", "Dorset", "Elm", "Foundry", "Garnet", "Harbor", "Ivy", "Juniper", "Kiln", "Linden", "Mill", "Orchard", "Quarry", "Willow"}
	buildings  = []string{"Court", "House", "Lofts", "Row", "Terrace", "Yard"}
	firstNames = []string{"Ada", "Bram", "Chidi", "Dara", "Emeka", "Farah", "Goran", "Hana", "Ines", "Jonas", "Keiko", "Luca", "Mira", "Noor", "Oskar", "Priya", "Rafael", "Sana", "Tomas", "Yara"}
	lastNames  = []string{"Abara", "Bennett", "Costa", "Dietrich", "Eriksen", "Fujita", "Gallo", "Haddad", "Ivanov", "Jensen", "Khan", "Lopez", "Moreau", "Novak", "Okafor", "Petrov", "Rossi", "Silva", "Tanaka", "Weber"}
	companies  = []string{"& Daughters", "Contracting", "Group", "Maintenance", "Services", "Works"}
	details    = []string{"First noticed this morning.", "It has been getting worse all week.", "Tenant is home after 5pm.", "Access through the front desk.", "It comes and goes."}
	complaints = map[string][]string{
		"plumbing":   {"Leak under the kitchen sink", "Water stain on the ceiling", "Slow bathroom drain", "No hot water"},
		"hvac":       {"Heating does not turn on", "Thermostat reads wrong", "Loud noise from the vent"},
		"electrical": {"Breaker keeps tripping", "Dead outlet in the bedroom", "Hallway light flickers"},
		"appliance":  {"Fridge is not cooling", "Oven will not ignite", "Dishwasher leaves standing water"},
		"pest":       {"Ants in the kitchen", "Signs of mice", "Wasp nest by the window"},
		"general":    {"Front door sticks", "Broken window latch", "Loose stair railing"},
	}
)
