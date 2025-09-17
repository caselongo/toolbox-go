package toolbox

import (
	"errors"
)

func SimplifyLine(x []float64, y []float64, tolerance float64) ([]float64, []float64, []int, error) {
	var indices []int
	for i := range x {
		indices = append(indices, i)
	}

	return simplifyLine(x, y, indices, tolerance, PointToLineDistance)
}

func SimplifyTrack(latitudes []float64, longitudes []float64, tolerance float64) ([]float64, []float64, []int, error) {
	var indices []int
	for i := range latitudes {
		indices = append(indices, i)
	}

	return simplifyLine(latitudes, longitudes, indices, tolerance, PointToGreatCircleDistance)
}

/*
simplifyLine thins out the provided line so that the resulting line is not further away from the original line than the provided distance in meters (tolerance).
After I developed this algorithm myself it turned out to be well-known as the Douglas–Peucker algorithm.
The algorithm also returns a slice of indices that indicate which items of the original slice have survived in the simplified slice.
*/
func simplifyLine(x []float64, y []float64, indices []int, tolerance float64, distanceFunction func(float64, float64, float64, float64, float64, float64) float64) ([]float64, []float64, []int, error) {
	if len(x) != len(y) {
		return nil, nil, nil, errors.New("x and y are not the same length")
	}

	if len(x) <= 2 {
		return x, y, indices, nil
	}

	iStart := 0
	iEnd := len(x) - 1
	i := iStart
	dMax := 0.0
	iMax := 0
	for i < iEnd-1 {
		d := distanceFunction(x[iStart], y[iStart], x[iEnd], y[iEnd], x[i], y[i])
		if d > tolerance {
			if d > dMax {
				dMax = d
				iMax = i
			}
		}

		i++
	}

	if iMax == 0 {
		// if all points lie within the threshold distance of a straight line we can just summarize this points by returning the start en end point
		return []float64{x[iStart], x[iEnd]}, []float64{y[iStart], y[iEnd]}, []int{indices[iStart], indices[iEnd]}, nil
	}

	// split the points with the last point of track1 equalling the first point of track2
	x1, y1, indices1, err := simplifyLine(x[:iMax+1], y[:iMax+1], indices[:iMax+1], tolerance, distanceFunction)
	if err != nil {
		return nil, nil, nil, err
	}
	x2, y2, indices2, err := simplifyLine(x[iMax:], y[iMax:], indices[iMax:], tolerance, distanceFunction)
	if err != nil {
		return nil, nil, nil, err
	}

	var xx []float64
	var yy []float64
	var newIndices []int
	xx = append(xx, x1...)
	yy = append(yy, y1...)
	newIndices = append(newIndices, indices1...)
	// skip the first element of track2 because it is equal with the last point of track1
	xx = append(xx, x2[1:]...)
	yy = append(yy, y2[1:]...)
	newIndices = append(newIndices, indices2[1:]...)

	if indices1[len(indices1)-1] != indices2[0] {
		return nil, nil, nil, errors.New("indices do not match")
	}

	return xx, yy, newIndices, nil
}
