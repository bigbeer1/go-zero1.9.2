package responsex

import (
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
)

// http返回
// http返回
func HttpResult(r *http.Request, w http.ResponseWriter, req interface{}, resp interface{}, err error, archiveRpc interface{}) {
	var isRequest int64
	// 请求判断
	if err != nil {
		// 失败
		isRequest = 0
		logx.WithContext(r.Context()).Errorf("【API-ERR】 : %+v ", err)
		resp = err
	} else {
		// 成功
		isRequest = 1
	}

	// 写入日志
	if archiveRpc != nil {
		// 用户登录信息
		//tokenData := jwtx.ParseToken(r.Context())
		//// 创建30秒协程写入日志
		//ctx, _ := context.WithTimeout(context.Background(), 30*time.Second)
		//// 协程写入日志
		//go WriteLog(ctx, tokenData, isRequest, r, req, resp, archiveRpc, "app")
	}

	fmt.Println(isRequest)

	httpx.WriteJson(w, http.StatusOK, resp)

}
