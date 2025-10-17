package ffmpeg

import (
	yerror "github.com/kane601/go-ytools/error"
)

var cancleErr = yerror.New(8, "external cancle")
var spaceErr = yerror.New(28, "No space left on device")
