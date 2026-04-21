package sqlite3vfs

import (
	"crypto/rand"
	"time"
)

type defaultVFSv1 struct {
	VFS
}

// OpenFilename forwards to the wrapped VFS's FilenameOpener if it
// implements the optional interface; otherwise it falls back to the
// plain Open using the filename string.
func (vfs *defaultVFSv1) OpenFilename(name Filename, flags OpenFlag) (File, OpenFlag, error) {
	if opener, ok := vfs.VFS.(FilenameOpener); ok {
		return opener.OpenFilename(name, flags)
	}
	return vfs.VFS.Open(name.String(), flags)
}

func (vfs *defaultVFSv1) Randomness(n []byte) int {
	i, err := rand.Read(n)
	if err != nil {
		panic(err)
	}
	return i
}

func (vfs *defaultVFSv1) Sleep(d time.Duration) {
	time.Sleep(d)
}

func (vfs *defaultVFSv1) CurrentTime() time.Time {
	return time.Now()
}
