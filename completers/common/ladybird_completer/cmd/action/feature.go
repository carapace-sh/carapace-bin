package action

import (
	"github.com/carapace-sh/carapace"
)

func ActionFeatures() carapace.Action {
	return carapace.ActionValues(
		"d3d12_video",
		"d3d12_video.bundled_ffmpeg",
		"d3d12_video.bundled_ffmpeg.av1",
		"d3d12_video.bundled_ffmpeg.vp9",
		"d3d12_video.media_foundation",
		"d3d12_video.media_foundation.h264",
		"d3d12_video.media_foundation.h265",
		"direct3d_video_import",
		"gpu_painting",
		"system_ffmpeg.h265_alpha_layers",
		"vaapi_video",
		"vaapi_video.bundled_ffmpeg",
		"vaapi_video.bundled_ffmpeg.av1",
		"vaapi_video.bundled_ffmpeg.vp9",
		"vaapi_video.system_ffmpeg",
		"vaapi_video.system_ffmpeg.h264",
		"vaapi_video.system_ffmpeg.h265",
		"vulkan_video",
		"vulkan_video.bundled_ffmpeg",
		"vulkan_video.bundled_ffmpeg.av1",
		"vulkan_video.bundled_ffmpeg.av1.keep_sequence_header_enable_ref_mvs_flag",
		"vulkan_video.bundled_ffmpeg.direct_export",
		"vulkan_video.bundled_ffmpeg.vp9",
		"vulkan_video.system_ffmpeg",
		"vulkan_video.system_ffmpeg.direct_export",
		"vulkan_video.system_ffmpeg.h264",
		"vulkan_video.system_ffmpeg.h265",
		"ycbcr_import",
	)
}
