package e

var msgFlags = map[int]string{
	SUCCESS:                        "ok",
	ERROR:                          "fail",
	INVALID_PARAMS:                 "invalid params",
	ERROR_EXIST_TAG:                "tag already exists",
	ERROR_NOT_EXIST_TAG:            "tag does not exist",
	ERROR_AUTH_CHECK_TOKEN_FAIL:    "token check failed",
	ERROR_AUTH_CHECK_TOKEN_TIMEOUT: "token expired",
	ERROR_AUTH_TOKEN:               "token generation failed",
	ERROR_AUTH:                     "auth failed",
	ERROR_UPLOAD_SAVE_IMAGE_FAIL:    "failed to save image",
	ERROR_UPLOAD_CHECK_IMAGE_FAIL:   "failed to check image",
	ERROR_UPLOAD_CHECK_IMAGE_FORMAT: "invalid image format",
}

func GetMsg(code int) string {
	if msg, ok := msgFlags[code]; ok {
		return msg
	}
	return ""
}
