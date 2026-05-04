package directives

type BoxOperatorInput struct {
	BottomLeft *CoordinatesInput `json:"bottomLeft,omitempty"`
	UpperRight *CoordinatesInput `json:"upperRight,omitempty"`
}
type CenterOperatorInput struct {
	CoordinatesInput
	Radius         *float64 `json:"radius,omitempty"`
	RadiusOperator *string  `json:"randianConversorOperator,omitempty"`
}
type GeometryOperatorInput struct {
	Type        string             `json:"type,omitempty"`
	Coordinates []CoordinatesInput `json:"coordinates,omitempty"`
}
type CoordinatesInput struct {
	Lat *float64 `json:"lat,omitempty"`
	Lon *float64 `json:"lon,omitempty"`
}

type GeoSpatialNear struct {
	PointCoordinates *CoordinatesInput `json:"pointCoordinates,omitempty"`
	MaxDistance      *float64          `json:"maxDistance,omitempty"`
	DistanceOperator *string           `json:"distanceOperator,omitempty"`
}
type GeoSpatialGeoWithinOperators struct {
	Box          BoxOperatorInput      `json:"box,omitempty"`
	Center       CenterOperatorInput   `json:"center,omitempty"`
	CenterSphere CenterOperatorInput   `json:"centerSphere,omitempty"`
	Geometry     GeometryOperatorInput `json:"geometry,omitempty"`
	Polygon      []CoordinatesInput    `json:"polygon,omitempty"`
}

func radiansCalc(operator string, value float32) (r float32) {
	switch operator {
	case "kilometer":
		r = value / 6378.1
	case "miles":
		r = value / 3963.2
	case "meter":
		r = value / (6378.1 * 1000)
	}
	return
}

// func (o *CenterOperatorInput) calc() (r float32) {
// 	switch *o.RadiusOperator {
// 	case "kilometer":
// 		r = float32(*o.Radius) / 6378.1
// 	case "miles":
// 		r = float32(*o.Radius) / 3963.2
// 	case "meter":
// 		r = float32(*o.Radius) / (6378.1 * 1000)
// 	}
// 	return
// }

func deegreeCalc(operator string, value float32) (r float32) {
	switch operator {
	case "kilometer":
		r = value / 111.32 //1km == 111.32 degrees
	case "miles":
		r = value / 69.171 //1mll == 69.171 degrees
	case "meter":
		r = value / (111.32 * 1000) //1mtr == 111320 degrees
	}
	return
}
