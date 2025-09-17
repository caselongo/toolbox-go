package toolbox

import (
	"errors"
)

// SummarizePolyline thins out a provided polyline so that the resulting polyline is not further away from the original polyline than the provided distance in meters (epsilon)
func SummarizePolyline(track []LatLng, epsilon float64) ([]LatLng, []int, error) {
	var indices []int
	for i := range track {
		indices = append(indices, i)
	}

	return summarizePolyline(track, indices, epsilon)
}

func summarizePolyline(track []LatLng, indices []int, epsilon float64) ([]LatLng, []int, error) {
	if len(track) <= 2 {
		return track, indices, nil
	}

	iStart := 0
	iEnd := len(track) - 1
	i := iStart
	dMax := 0.0
	iMax := 0
	for i < iEnd-1 {
		d := PointToGreatCircleDistance(track[iStart], track[iEnd], track[i])
		if d > epsilon {
			if d > dMax {
				dMax = d
				iMax = i
			}
		}

		i++
	}

	if iMax == 0 {
		// if all points lie within the threshold distance of a straight line we can just summarize this track by returning the start en end point
		return []LatLng{track[iStart], track[iEnd]}, []int{indices[iStart], indices[iEnd]}, nil
	}

	// split the track with the last point of track1 equalling the first point of track2
	track1, indices1, err := summarizePolyline(track[:iMax+1], indices[:iMax+1], epsilon)
	if err != nil {
		return nil, nil, err
	}
	track2, indices2, err := summarizePolyline(track[iMax:], indices[iMax:], epsilon)
	if err != nil {
		return nil, nil, err
	}

	var newTrack []LatLng
	var newIndices []int
	newTrack = append(newTrack, track1...)
	newIndices = append(newIndices, indices1...)
	// skip the first element of track2 because it is equal with the last point of track1
	newTrack = append(newTrack, track2[1:]...)
	newIndices = append(newIndices, indices2[1:]...)

	if indices1[len(indices1)-1] != indices2[0] {
		return nil, nil, errors.New("indices do not match")
	}

	return newTrack, newIndices, nil
}
