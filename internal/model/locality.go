package model

// LocalityCoordinates is the map position of every locality the portal seeds.
// The map draws events and offers across the whole country, so a locality
// without coordinates would silently disappear from it; keeping the table in
// one place lets the aggregator place an article exactly where its town is.
var LocalityCoordinates = map[string][2]float64{
	"bilgoraj":    {50.5410, 22.7220},
	"tereszpol":   {50.5778, 22.8794},
	"jozefow":     {50.4811, 23.0536},
	"tarnogrod":   {50.3611, 22.7425},
	"turobin":     {50.8261, 22.7439},
	"aleksandrow": {50.4578, 22.8936},
	"biszcza":     {50.4894, 22.6419},
	"lukowa":      {50.4086, 22.9436},
	"goraj":       {50.7217, 22.7997},
	"ksiezpol":    {50.5497, 22.6722},
	"obsza":       {50.3297, 23.0114},
	"potok-gorny": {50.4528, 22.5908},
	"frampol":     {50.6736, 22.6708},
}
