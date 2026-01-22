// Copyright 2024 LiveKit, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package opus

import (
	msdk "github.com/livekit/media-sdk"
	"github.com/livekit/media-sdk/rtp"
	"github.com/livekit/protocol/logger"
)

const (
	SDPName  = "opus/48000"
	channels = 1 // Mono to match SIP server configuration
)

func init() {
	msdk.RegisterCodec(rtp.NewAudioCodec(msdk.CodecInfo{
		SDPName:      SDPName,
		SampleRate:   48000,
		RTPClockRate: 48000,
		RTPDefType:   0,     // Dynamic payload type
		RTPIsStatic:  false, // Opus uses dynamic payload types
		Priority:     10,    // Higher priority than G711/G722
		FileExt:      "opus",
	}, decodeRTP, encodeRTP))
}

func decodeRTP(w msdk.PCM16Writer) msdk.WriteCloser[Sample] {
	// Use mono (1 channel) to match SIP server configuration
	codec, err := Decode(w, channels, logger.GetLogger())
	if err != nil {
		// Fallback: this shouldn't happen as Decode validates parameters
		panic(err)
	}
	return codec
}

func encodeRTP(w msdk.WriteCloser[Sample]) msdk.PCM16Writer {
	// Use mono (1 channel) to match SIP server configuration
	codec, err := Encode(w, channels, logger.GetLogger())
	if err != nil {
		// Fallback: this shouldn't happen as Encode creates the encoder
		panic(err)
	}
	return codec
}
