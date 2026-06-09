
package logging

import (
    "fmt"
    "time"
    "my-gin-example/pkg/setting"
)

func getLogFilePath() string {
    return setting.AppSetting.RuntimeRootPath + setting.AppSetting.LogSavePath
}

func getLogFileName() string {
    return fmt.Sprintf("%s%s.%s",
        setting.AppSetting.LogSaveName,
        time.Now().Format(setting.AppSetting.TimeFormat),
        setting.AppSetting.LogFileExt,
    )
}