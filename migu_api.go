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

	timestamp := strconv.FormatInt(
		time.Now().UnixMilli(),
		10,
	)

	appVersion := "2600034600"

	str := timestamp + pid + appVersion[:8]

	md5Value := MD5(str)

	salt := fmt.Sprintf(
		"%06d25",
		rand.Intn(1000000),
	)

	suffix := "2cac4f2c6c3346a5b34e085725ef7e33migu" + salt[:4]

	sign := MD5(md5Value + suffix)

	params := url.Values{}

	params.Set("sign", sign)
	params.Set("rateType", strconv.Itoa(rateType))
	params.Set("contId", pid)
	params.Set("timestamp", timestamp)
	params.Set("salt", salt)
	// Remove flvEnable=true so Migu returns m3u8 instead of flv
	params.Set("super4k", "true")
	params.Set("h265N", "true")

	reqURL := "https://play.miguvideo.com/playurl/v1/play/playurl?" + params.Encode()

	req, err := http.NewRequest(
		"GET",
		reqURL,
		nil,
	)

	if err != nil {
		return "", err
	}

	req.Header.Set("AppVersion", appVersion)
	req.Header.Set("TerminalId", "android")
	req.Header.Set("X-UP-CLIENT-CHANNEL-ID", "2600034600-99000-201600010010028")
	req.Header.Set(
		"ClientId",
		MD5(strconv.FormatInt(time.Now().UnixMilli(), 10)),
	)
	req.Header.Set("appCode", "miguvideo_default_android")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		Rid  string `json:"rid"`
		Body struct {
			URLInfo struct {
				URL string `json:"url"`
			} `json:"urlInfo"`
		} `json:"body"`
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	finalURL := result.Body.URLInfo.URL
	if finalURL == "" {
		return "", fmt.Errorf(
			"empty play url rid=%s response=%s",
			result.Rid,
			string(body),
		)
	}

	// Retry mechanism ported directly from fetchURLByAndroid720p.js
	noRedirectClient := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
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