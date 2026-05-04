package scalars

import (
	"strings"

	"github.com/codingsince1985/geo-golang/openstreetmap"
	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type GeoAddress string

func NewGeoAddressScalar() (r resolvers.Scalar) {
	var scalar *GeoAddress
	r = scalar
	return
}

func (o *GeoAddress) Set(value interface{}) (r interface{}, err definitionError.GQLError) {
	r = value
	return
}
func (o *GeoAddress) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	var data map[string]interface{} = resolved.Resolved.Map()
	if data["Headquarter"] != nil {
		headquarter := data["Headquarter"].(map[string]interface{})
		geocoding := openstreetmap.Geocoder()
		address, geoErr := geocoding.ReverseGeocode(float64(headquarter["Lat"].(Latitude)), float64(headquarter["Lon"].(Longitude)))

		if geoErr == nil {
			prepareData := []string{
				strings.TrimSpace(address.City),
				strings.TrimSpace(address.State),
				strings.TrimSpace(address.Country),
			}
			var dataReturn []string
			for _, str := range prepareData {
				if str != "" {
					dataReturn = append(dataReturn, str)
				}
			}
			r = strings.Join(dataReturn, ", ")
		}
	}
	return
}
