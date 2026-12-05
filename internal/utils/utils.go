package utils

func ByteToGygabite(val uint64) float32 {
	return float32(val) / (1024 * 1024 * 1024)
}
