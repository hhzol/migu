package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"crypto/md5"
	"encoding/hex"
)


func requestMigu(
	pid string,
	rateType int,
) (string, error) {

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)

	// 新版 Android 客户端参数
	appVersion := "26000370"
	appVersionHeader := "2600037000"
	channelID := "2600037000-99000-200300220100002"

	// 新版签名算法
	str := timestamp + pid + appVersion
	md5Value := MD5(str)

	salt := "1230024"
	suffix := "3ce941cc3cbc40528bfd1c64f9fdf6c0migu0123"
	sign := MD5(md5Value + suffix)

	// 新版播放请求参数
	params := url.Values{}
	params.Set("sign", sign)
	params.Set("rateType", strconv.Itoa(rateType))
	params.Set("contId", pid)
	params.Set("timestamp", timestamp)
	params.Set("salt", salt)
	params.Set("flvEnable", "true")
	params.Set("super4k", "true")
	params.Set("h265N", "true")
	params.Set("4kvivid", "true")
	params.Set("2Kvivid", "true")
	params.Set("vivid", "2")

	reqURL := "https://play.miguvideo.com/playurl/v1/play/playurl?" + params.Encode()

	// 新版请求 Header
	headers := http.Header{}
	headers.Set("AppVersion", appVersionHeader)
	headers.Set("TerminalId", "android")
	headers.Set("X-UP-CLIENT-CHANNEL-ID", channelID)

	// 不发送 ClientId 和 appCode

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	request := func() ([]byte, error) {
		req, err := http.NewRequest("GET", reqURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header = headers.Clone()

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		return io.ReadAll(resp.Body)
	}

	// 解析播放接口响应
	var result struct {
		Rid  string `json:"rid"`
		Body struct {
			URLInfo struct {
				URL      string `json:"url"`
				RateType string `json:"rateType"`
			} `json:"urlInfo"`
			Content struct {
				ContID string `json:"contId"`
			} `json:"content"`
		} `json:"body"`
	}

	body, err := request()
	if err != nil {
		return "", err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// 会员权限不足时，按照上游逻辑降低画质重试
	if result.Rid == "TIPS_NEED_MEMBER" {
		respRateType, _ := strconv.Atoi(result.Body.URLInfo.RateType)

		if respRateType > 4 {
			rateType = 4
		} else {
			rateType = 3
		}

		params.Set("rateType", strconv.Itoa(rateType))
		reqURL = "https://play.miguvideo.com/playurl/v1/play/playurl?" + params.Encode()

		body, err = request()
		if err != nil {
			return "", err
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return "", err
		}

		if result.Rid == "TIPS_NEED_MEMBER" {
			rateType = 3
			params.Set("rateType", "3")
			reqURL = "https://play.miguvideo.com/playurl/v1/play/playurl?" + params.Encode()

			body, err = request()
			if err != nil {
				return "", err
			}

			if err := json.Unmarshal(body, &result); err != nil {
				return "", err
			}
		}
	}

	finalURL := result.Body.URLInfo.URL

	if finalURL == "" {
		return "", fmt.Errorf(
			"empty play url rid=%s response=%s",
			result.Rid,
			string(body),
		)
	}

	// 使用服务端返回的节目 ID
	if result.Body.Content.ContID != "" {
		pid = result.Body.Content.ContID
	}

	// 检查播放地址重定向
	noRedirectClient := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	for z := 1; z <= 6; z++ {
		checkReq, err := http.NewRequest("GET", finalURL, nil)
		if err != nil {
			break
		}

		checkResp, err := noRedirectClient.Do(checkReq)
		if err != nil {
			break
		}

		checkResp.Body.Close()

		location := checkResp.Header.Get("Location")

		if location == "" {
			time.Sleep(150 * time.Millisecond)
			continue
		}

		if !strings.HasPrefix(location, "http://bofang") {
			finalURL = location
			break
		}

		time.Sleep(150 * time.Millisecond)
	}

	return finalURL, nil
}


func GetAndroidURL(
	pid string,
	rateType int,
	playbackBegin string,
	playbackEnd string,
) (string, error) {

	playURL, err := requestMigu(
		pid,
		rateType,
	)

	if err != nil {
		return "", err
	}

	playURL = addDDCalcu(
		playURL,
		pid,
		rateType,
		"",
	)

	if playbackBegin != "" {
		sep := "&"
		if !strings.Contains(playURL, "?") {
			sep = "?"
		}

		playURL += sep + "playbackbegin=" + playbackBegin

		if playbackEnd != "" {
			playURL += "&playbackend=" + playbackEnd
		}
	}

	return playURL, nil
}

func addDDCalcu(
	playURL string,
	pid string,
	rateType int,
	userID string,
) string {

	if !strings.Contains(
		playURL,
		"puData=",
	) {
		return playURL
	}

	arr := strings.Split(
		playURL,
		"&puData=",
	)

	if len(arr) < 2 {
		return playURL
	}

	puData := arr[1]

	if i := strings.Index(puData, "&"); i >= 0 {
		puData = puData[:i]
	}

	dd := getddCalcu(
		puData,
		pid,
		rateType,
		userID,
	)

	if dd != "" {
		playURL += "&ddCalcu=" + dd
	}

	playURL += "&sv=10004&ct=android"

	return playURL
}

// MD5 calculates the MD5 hash of a string
func MD5(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}
