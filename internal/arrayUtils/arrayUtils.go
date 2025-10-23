package arrayUtils

// divide an string array into smaller array's
func DivideArray(arr []string, chunkSize int) [][]string {
	var chunkedStrings [][]string

	for i := 0; i < len(arr); i += chunkSize {
		end := i + chunkSize
		if end > len(arr) {
			end = len(arr)
		}
		chunkedStrings = append(chunkedStrings, arr[i:end])
	}

	return chunkedStrings
}