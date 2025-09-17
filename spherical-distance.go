package toolbox

import (
	"math"
)

const earthRadius = 6371000.0 // meters

type LatLng struct {
	Lat float64 // degrees
	Lng float64 // degrees
}

// helper: degrees → radians
func deg2rad(d float64) float64 {
	return d * math.Pi / 180.0
}

// convert lat/lng to 3D unit vector on sphere
func toVector(p LatLng) (x, y, z float64) {
	lat := deg2rad(p.Lat)
	lng := deg2rad(p.Lng)
	x = math.Cos(lat) * math.Cos(lng)
	y = math.Cos(lat) * math.Sin(lng)
	z = math.Sin(lat)
	return
}

// cross product of two 3D vectors
func cross(ax, ay, az, bx, by, bz float64) (x, y, z float64) {
	x = ay*bz - az*by
	y = az*bx - ax*bz
	z = ax*by - ay*bx
	return
}

// dot product of two 3D vectors
func dot(ax, ay, az, bx, by, bz float64) float64 {
	return ax*bx + ay*by + az*bz
}

// norm (length) of a 3D vector
func norm(x, y, z float64) float64 {
	return math.Sqrt(x*x + y*y + z*z)
}

// PointToGreatCircleDistance returns the distance from point p3 to great circle through p1, p2 (in meters)
func PointToGreatCircleDistance(lat1, lng1, lat2, lng2, lat3, lng3 float64) float64 {
	p1 := LatLng{lat1, lng1}
	p2 := LatLng{lat2, lng2}
	p3 := LatLng{lat3, lng3}

	x1, y1, z1 := toVector(p1)
	x2, y2, z2 := toVector(p2)
	x3, y3, z3 := toVector(p3)

	// normal vector of great circle through p1 and p2
	nx, ny, nz := cross(x1, y1, z1, x2, y2, z2)

	// numerator = |dot(n, p3)|
	num := math.Abs(dot(nx, ny, nz, x3, y3, z3))
	den := norm(nx, ny, nz)

	if den == 0 {
		// degenerate case: p1 and p2 are the same
		// just return haversine distance from p1 to p3
		return HaversineDistance(p1, p3)
	}

	// angular distance in radians
	angle := math.Asin(num / den)

	return angle * earthRadius
}

// HaversineDistance returns the distance across the globe between two points on the sphere
func HaversineDistance(p1, p2 LatLng) float64 {
	lat1 := deg2rad(p1.Lat)
	lat2 := deg2rad(p2.Lat)
	dlat := lat2 - lat1
	dlng := deg2rad(p2.Lng - p1.Lng)

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlng/2)*math.Sin(dlng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}
