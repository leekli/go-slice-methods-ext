package methods

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvery_EmptySlice_ReturnsTrue(test *testing.T) {
	// See https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/every#description
	input := []int{}
	callback := func(elem int, index int) bool { return elem == 0 }

	output := Every(input, callback)

	assert.NotPanics(test, func() { Every(input, callback) })
	assert.Equal(test, true, output)
}

func TestEvery_SingleElementSlice_VaryingTypes_ReturnsTrue(test *testing.T) {
	stringSlice := []string{"A"}
	stringCallback := func(elem string, index int) bool { return elem == "A" }

	output := Every(stringSlice, stringCallback)

	assert.NotPanics(test, func() { Every(stringSlice, stringCallback) })
	assert.Equal(test, true, output)

	intSlice := []int{5}
	intCallBack := func(elem int, index int) bool { return elem >= 0 }

	output = Every(intSlice, intCallBack)

	assert.NotPanics(test, func() { Every(intSlice, intCallBack) })
	assert.Equal(test, true, output)

	floatSlice := []float32{1.3}
	floatCallback := func(elem float32, index int) bool { return elem >= 1.3 }

	output = Every(floatSlice, floatCallback)

	assert.NotPanics(test, func() { Every(floatSlice, floatCallback) })
	assert.Equal(test, true, output)

	boolSlice := []bool{false}
	boolCallback := func(elem bool, index int) bool { return elem == false }

	output = Every(boolSlice, boolCallback)

	assert.NotPanics(test, func() { Every(boolSlice, boolCallback) })
	assert.Equal(test, true, output)
}

func TestEvery_MultiplelementSlice_VaryingTypes_ReturnsTrue(test *testing.T) {
	stringSlice := []string{"A", "B", "C"}
	stringCallback := func(elem string, index int) bool { return elem == "A" || elem == "B" || elem == "C"}

	output := Every(stringSlice, stringCallback)

	assert.NotPanics(test, func() { Every(stringSlice, stringCallback) })
	assert.Equal(test, true, output)

	intSlice := []int{1, 5, 7, 9}
	intCallBack := func(elem int, index int) bool { return elem <= 10 }

	output = Every(intSlice, intCallBack)

	assert.NotPanics(test, func() { Every(intSlice, intCallBack) })
	assert.Equal(test, true, output)

	floatSlice := []float32{1.3, 2.1, 0.2, 0.9, 4.9}
	floatCallback := func(elem float32, index int) bool { return elem <= 5.0 }

	output = Every(floatSlice, floatCallback)

	assert.NotPanics(test, func() { Every(floatSlice, floatCallback) })
	assert.Equal(test, true, output)

	boolSlice := []bool{true, true, true, true, true}
	boolCallback := func(elem bool, index int) bool { return elem == true }

	output = Every(boolSlice, boolCallback)

	assert.NotPanics(test, func() { Every(boolSlice, boolCallback) })
	assert.Equal(test, true, output)
}

func TestEvery_SingleElementSlice_VaryingTypes_ReturnsFalse(test *testing.T) {
	stringSlice := []string{"A"}
	stringCallback := func(elem string, index int) bool { return elem == "B" }

	output := Every(stringSlice, stringCallback)

	assert.NotPanics(test, func() { Every(stringSlice, stringCallback) })
	assert.Equal(test, false, output)

	intSlice := []int{5}
	intCallBack := func(elem int, index int) bool { return elem > 5 }

	output = Every(intSlice, intCallBack)

	assert.NotPanics(test, func() { Every(intSlice, intCallBack) })
	assert.Equal(test, false, output)

	floatSlice := []float32{1.3}
	floatCallback := func(elem float32, index int) bool { return elem > 1.3 }

	output = Every(floatSlice, floatCallback)

	assert.NotPanics(test, func() { Every(floatSlice, floatCallback) })
	assert.Equal(test, false, output)

	boolSlice := []bool{false}
	boolCallback := func(elem bool, index int) bool { return elem == true }

	output = Every(boolSlice, boolCallback)

	assert.NotPanics(test, func() { Every(boolSlice, boolCallback) })
	assert.Equal(test, false, output)
}

func TestEvery_MultiplelementSlice_VaryingTypes_ReturnsFalse(test *testing.T) {
	stringSlice := []string{"A", "B", "C"}
	stringCallback := func(elem string, index int) bool { return elem == "X" || elem == "Y" || elem == "Z"}

	output := Every(stringSlice, stringCallback)

	assert.NotPanics(test, func() { Every(stringSlice, stringCallback) })
	assert.Equal(test, false, output)

	intSlice := []int{1, 5, 7, 9}
	intCallBack := func(elem int, index int) bool { return elem >= 10 }

	output = Every(intSlice, intCallBack)

	assert.NotPanics(test, func() { Every(intSlice, intCallBack) })
	assert.Equal(test, false, output)

	floatSlice := []float32{1.3, 2.1, 0.2, 0.9, 4.9}
	floatCallback := func(elem float32, index int) bool { return elem >= 5.0 }

	output = Every(floatSlice, floatCallback)

	assert.NotPanics(test, func() { Every(floatSlice, floatCallback) })
	assert.Equal(test, false, output)

	boolSlice := []bool{true, true, true, true, true}
	boolCallback := func(elem bool, index int) bool { return elem == false }

	output = Every(boolSlice, boolCallback)

	assert.NotPanics(test, func() { Every(boolSlice, boolCallback) })
	assert.Equal(test, false, output)
}

func TestEvery_MultiplelementSlice_VaryingTypes_ReturnsFalseIfSomeTrueAndSomeFalse(test *testing.T) {
	stringSlice := []string{"A", "B", "C"}
	stringCallback := func(elem string, index int) bool { return elem == "A" || elem == "B"}

	output := Every(stringSlice, stringCallback)

	assert.NotPanics(test, func() { Every(stringSlice, stringCallback) })
	assert.Equal(test, false, output)

	intSlice := []int{1, 5, 10, 9}
	intCallBack := func(elem int, index int) bool { return elem > 1 && elem < 10 }

	output = Every(intSlice, intCallBack)

	assert.NotPanics(test, func() { Every(intSlice, intCallBack) })
	assert.Equal(test, false, output)

	floatSlice := []float32{1.3, 2.1, 0.2, 0.9, 4.9}
	floatCallback := func(elem float32, index int) bool { return elem > 1.0 && elem <= 4.8 }

	output = Every(floatSlice, floatCallback)

	assert.NotPanics(test, func() { Every(floatSlice, floatCallback) })
	assert.Equal(test, false, output)

	boolSlice := []bool{true, true, false, true, true}
	boolCallback := func(elem bool, index int) bool { return elem == true }

	output = Every(boolSlice, boolCallback)

	assert.NotPanics(test, func() { Every(boolSlice, boolCallback) })
	assert.Equal(test, false, output)
}

func TestEvery_InvokesCallbackFunction_ForCorrectNumOfSliceElementTimes(test *testing.T) {
	input := []string{"Hello", "World"}
	count := 0
	callback := func(elem string, index int) bool {
		count++

		return true
	}

	Every(input, callback)

	assert.Equal(test, count, len(input))
}

func TestEvery_IterationPassesInCorrectOrder(test *testing.T) {
	input := []string{"A", "AB", "ABC"}
	var collectedElements []string
	var collectedIndices []int

	callback := func(elem string, index int) bool {
		collectedElements = append(collectedElements, elem)
		collectedIndices = append(collectedIndices, index)

		return true
	}

	output := Every(input, callback)

	assert.Equal(test, []string{"A", "AB", "ABC"}, collectedElements)
	assert.Equal(test, []int{0, 1, 2}, collectedIndices)
	assert.Equal(test, true, output)
}
