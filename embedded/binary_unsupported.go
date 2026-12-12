//go:build !windows || !amd64

package embedded

const synthName = ""

func extract(string) error {
	return ErrUnavailable
}
