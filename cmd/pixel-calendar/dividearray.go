package main

func divideArray(arr []string, chunkSize int) [][]string {
	var dividedArrays [][]string

	for i := 0; i < len(arr); i += chunkSize {
		end := i + chunkSize
		if end > len(arr) {
			end = len(arr)
		}
		dividedArrays = append(dividedArrays, arr[i:end])
	}

	return dividedArrays
}
