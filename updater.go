package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type MiguProgramResponse struct {
	Body MiguProgramBody `json:"body"`
}

type MiguProgramBody struct {
	LiveList []Category `json:"liveList"`
	DataList []DataItem `json:"dataList"`
}

type Category struct {
	Name     string     `json:"name"`
	VomsID   string     `json:"vomsID"`
	FitArea  []string   `json:"fitArea"`
	DataList []DataItem `json:"dataList"`
}

type DataItem struct {
	Name string   `json:"name"`
	PID  string   `json:"pID"`
	Pics MiguPics `json:"pics"`
}

type MiguPics struct {
	HighResolutionH string `json:"highResolutionH"`
}

type PEMatchListResp struct {
	Body struct {
		Days      []string              `json:"days"`
		MatchList map[string][]PEMatch `json:"matchList"`
	} `json:"body"`
}

type PEMatch struct {
	MgdbId          string           `json:"mgdbId"`
	PkInfoTitle     string           `json:"pkInfoTitle"`
	CompetitionName string           `json:"competitionName"`
	CompetitionLogo string           `json:"competitionLogo"`
	ConfrontTeams   []PEConfrontTeam `json:"confrontTeams"`
}

type PEConfrontTeam struct {
	Name string `json:"name"`
}

type PEBasicDataResp struct {
	Body struct {
		EndTime       int64           `json:"endTime"`
		Keyword       string          `json:"keyword"`
		MultiPlayList PEMultiPlayList `json:"multiPlayList"`
	} `json:"body"`
}

type PEMultiPlayList struct {
	ReplayList []PEPlayItem `json:"replayList"`
	LiveList   []PEPlayItem `json:"liveList"`
	PreList    []PEPreItem  `json:"preList"`
}

type PEPlayItem struct {
	Name         string `json:"name"`
	PID          string `json:"pID"`
	StartTimeStr string `json:"startTimeStr"`
}

type PEPreItem struct {
	StartTimeStr string `json:"startTimeStr"`
}

type PEReplayResp struct {
	Body struct {
		ReplayList []PEPlayItem `json:"replayList"`
	} `json:"body"`
}

func fetchJSONRaw(url string, target interface{}) error {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://www.miguvideo.com/")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, target)
}

func uniqueData(liveList []Category) []Category {
	type TempItem struct {
		DataItem
		CategoryName string
	}

	var allItems []TempItem
	for _, cat := range liveList {
		for _, prog := range cat.DataList {
			allItems = append(allItems, TempItem{
				DataItem:     prog,
				CategoryName: cat.Name,
			})
		}
	}

	seen := make(map[string]bool)
	var uniqueItems []TempItem
	for _, item := range allItems {
		if !seen[item.Name] {
			seen[item.Name] = true
			uniqueItems = append(uniqueItems, item)
		}
	}

	categoryMap := make(map[string][]DataItem)
	for _, cat := range liveList {
		categoryMap[cat.Name] = []DataItem{}
	}

	for _, item := range uniqueItems {
		categoryMap[item.CategoryName] = append(categoryMap[item.CategoryName], item.DataItem)
	}

	for i := range liveList {
		liveList[i].DataList = categoryMap[liveList[i].Name]
	}

	return liveList
}

func cateList() ([]Category, error) {
	url := "https://program-sc.miguvideo.com/live/v2/tv-data/1ff892f2b5ab4a79be6e25b69d2f5d05"
	var resp MiguProgramResponse
	err := fetchJSONRaw(url, &resp)
	if err != nil {
		return nil, err
	}

	hotCategory := "\u70ed\u95e8"  // hot
	cctvCategory := "\u592e\u89c6" // cctv

	var liveList []Category
	for _, item := range resp.Body.LiveList {
		if item.Name != hotCategory {
			liveList = append(liveList, item)
		}
	}

	sort.SliceStable(liveList, func(i, j int) bool {
		if liveList[i].Name == cctvCategory {
			return true
		}
		if liveList[j].Name == cctvCategory {
			return false
		}
		return i < j
	})

	return liveList, nil
}

func mergeCategory(cates []Category) []Category {
	mergeTVCategory := os.Getenv("mergeTVCategory")
	customMergeCategory := os.Getenv("customMergeCategory")

	isMergeEnabled := mergeTVCategory != "false"

	cctvCategory := "\u592e\u89c6"      // cctv
	localCategory := "\u5730\u65b9"     // local
	satelliteCategory := "\u536b\u89c6" // satellite

	isProtected := func(name string) bool {
		return name == cctvCategory || name == localCategory || name == satelliteCategory
	}

	var processCategory []Category
	otherCategory := Category{
		Name:     "Other",
		VomsID:   "",
		FitArea:  []string{"10000"},
		DataList: []DataItem{},
	}

	if isMergeEnabled {
		for _, cate := range cates {
			if isProtected(cate.Name) {
				processCategory = append(processCategory, cate)
				continue
			}

			if len(cate.DataList) <= 11 {
				otherCategory.DataList = append(otherCategory.DataList, cate.DataList...)
			} else {
				processCategory = append(processCategory, cate)
			}
		}
		if len(otherCategory.DataList) > 0 {
			processCategory = append(processCategory, otherCategory)
		}
	} else if customMergeCategory != "" {
		customMergeCategorySet := make(map[string]bool)
		var splitCats []string

		if strings.Contains(customMergeCategory, ",") {
			splitCats = strings.Split(customMergeCategory, ",")
		} else if strings.Contains(customMergeCategory, "\uff0c") {
			splitCats = strings.Split(customMergeCategory, "\uff0c")
		} else {
			splitCats = []string{customMergeCategory}
		}

		for _, catStr := range splitCats {
			trimmed := strings.TrimSpace(catStr)
			if trimmed != "" {
				customMergeCategorySet[trimmed] = true
			}
		}

		for _, cate := range cates {
			if isProtected(cate.Name) {
				processCategory = append(processCategory, cate)
				continue
			}

			if customMergeCategorySet[cate.Name] {
				otherCategory.DataList = append(otherCategory.DataList, cate.DataList...)
			} else {
				processCategory = append(processCategory, cate)
			}
		}
		if len(otherCategory.DataList) > 0 {
			processCategory = append(processCategory, otherCategory)
		}
	}

	if len(processCategory) == 0 {
		return cates
	}
	return processCategory
}

func dataList() ([]Category, error) {
	cates, err := cateList()
	if err != nil {
		return nil, err
	}

	for i := range cates {
		if cates[i].VomsID == "" {
			continue
		}
		url := "https://program-sc.miguvideo.com/live/v2/tv-data/" + cates[i].VomsID
		var resp MiguProgramResponse
		err := fetchJSONRaw(url, &resp)
		if err == nil && resp.Body.DataList != nil {
			cates[i].DataList = resp.Body.DataList
		} else {
			cates[i].DataList = []DataItem{}
		}
		time.Sleep(30 * time.Millisecond)
	}

	cates = uniqueData(cates)
	cates = mergeCategory(cates)

	return cates, nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func appendString(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(text)
	return err
}

func Update(hours int) error {
	ignoreCategory := os.Getenv("ignoreCategory")
	ignoreSet := make(map[string]bool)
	if ignoreCategory != "" {
		var splitCats []string
		if strings.Contains(ignoreCategory, ",") {
			splitCats = strings.Split(ignoreCategory, ",")
		} else if strings.Contains(ignoreCategory, "\uff0c") {
			splitCats = strings.Split(ignoreCategory, "\uff0c")
		} else {
			splitCats = []string{ignoreCategory}
		}
		for _, cat := range splitCats {
			trimmed := strings.TrimSpace(cat)
			if trimmed != "" {
				ignoreSet[trimmed] = true
			}
		}
	}

	if !ignoreSet["TV"] {
		if err := updateTV(ignoreSet); err != nil {
			fmt.Printf("Error updating TV data: %v\n", err)
		}
	} else {
		fmt.Println("TV update skipped")
	}

	if !ignoreSet["PE"] {
		if err := updatePE(ignoreSet); err != nil {
			fmt.Printf("Error updating PE data: %v\n", err)
		}
	} else {
		fmt.Println("PE update skipped")
	}

	return nil
}

func updateTV(ignoreSet map[string]bool) error {
	start := time.Now()
	interfaceBak := "files/interface.txt.bak"
	interfaceTxtBak := "files/interfaceTXT.txt.bak"

	categories, err := dataList()
	if err != nil {
		return fmt.Errorf("failed to fetch TV list: %v", err)
	}

	// 
	os.WriteFile(interfaceBak, []byte("#EXTM3U catchup=\"append\" catchup-source=\"?playbackbegin=${(b)yyyyMMddHHmmss}&playbackend=${(e)yyyyMMddHHmmss}\"\n"), 0644)
	os.WriteFile(interfaceTxtBak, []byte(""), 0644)

	fmt.Println("Updating TV channels...")

	for _, cat := range categories {
		if ignoreSet[cat.Name] {
			fmt.Printf("TV Category: %s skipped\n", cat.Name)
			continue
		}

		if len(cat.DataList) == 0 {
			continue
		}

		appendString(interfaceTxtBak, fmt.Sprintf("%s,#genre#\n", cat.Name))

		for _, item := range cat.DataList {
			// M3U
			m3uLine := fmt.Sprintf("#EXTINF:-1 tvg-id=\"%s\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n${replace}/%s\n",
				item.Name, item.Name, item.Pics.HighResolutionH, cat.Name, item.Name, item.PID)
			appendString(interfaceBak, m3uLine)

			// TXT
			txtLine := fmt.Sprintf("%s,${replace}/%s\n", item.Name, item.PID)
			appendString(interfaceTxtBak, txtLine)
		}
		fmt.Printf("Category: %s updated (%d channels)\n", cat.Name, len(cat.DataList))
	}

	os.Rename(interfaceBak, "files/interface.txt")
	os.Rename(interfaceTxtBak, "files/interfaceTXT.txt")

	fmt.Printf("TV update completed in %.2f seconds\n", time.Since(start).Seconds())
	return nil
}

func updatePE(ignoreSet map[string]bool) error {
	start := time.Now()
	url := "http://v0-sc.miguvideo.com/vms-match/v6/staticcache/basic/match-list/normal-match-list/0/all/default/1/miguvideo"

	var datas PEMatchListResp
	err := fetchJSONRaw(url, &datas)
	if err != nil {
		return fmt.Errorf("failed to fetch PE data: %v", err)
	}

	interfaceBak := "files/interface.txt.bak"
	interfaceTxtBak := "files/interfaceTXT.txt.bak"

	if ignoreSet["TV"] {
		os.WriteFile(interfaceBak, []byte("#EXTM3U catchup=\"append\" catchup-source=\"?playbackbegin=${(b)yyyyMMddHHmmss}&playbackend=${(e)yyyyMMddHHmmss}\"\n"), 0644)
		os.WriteFile(interfaceTxtBak, []byte(""), 0644)
	} else {
		copyFile("files/interface.txt", interfaceBak)
		copyFile("files/interfaceTXT.txt", interfaceTxtBak)
	}

	fmt.Println("Updating PE data...")

	prefixSports := "\u4f53\u80b2-"
	termYesterday := "\u6628\u5929"
	termToday := "\u4eca\u5929"
	termTomorrow := "\u660e\u5929"

	reExcludes := regexp.MustCompile(".*(?:\u96c6\u9526|\u8bad\u7ec3).*")
	reReplay := regexp.MustCompile(".*(?:\u56de\u653e|\u8d5b).*")
	reHighlights := regexp.MustCompile(".*\u96c6\u9526.*")

	dateString := time.Now().Format("20060102")

	for i := 1; i < 4 && i < len(datas.Body.Days); i++ {
		date := datas.Body.Days[i]
		if len(date) < 8 {
			continue
		}

		monthDay := fmt.Sprintf("%s-%s", date[4:6], date[6:8])
		relativeDate := termYesterday + monthDay

		if date == dateString {
			relativeDate = termToday + monthDay
		} else if date > dateString {
			relativeDate = termTomorrow + monthDay
		}

		relPrefix := relativeDate
		if len([]rune(relativeDate)) >= 2 {
			relPrefix = string([]rune(relativeDate)[:2])
		}

		if ignoreSet[prefixSports+relPrefix] {
			fmt.Printf("PE category %s%s skipped\n", prefixSports, relativeDate)
			continue
		}

		groupTitle := prefixSports + relativeDate
		appendString(interfaceTxtBak, fmt.Sprintf("%s,#genre#\n", groupTitle))

		matches := datas.Body.MatchList[date]
		for _, match := range matches {
			pkInfoTitle := match.PkInfoTitle
			if len(match.ConfrontTeams) >= 2 {
				pkInfoTitle = fmt.Sprintf("%sVS%s", match.ConfrontTeams[0].Name, match.ConfrontTeams[1].Name)
			}

			peUrl := fmt.Sprintf("https://vms-sc.miguvideo.com/vms-match/v6/staticcache/basic/basic-data/%s/miguvideo", match.MgdbId)
			var peResult PEBasicDataResp
			err := fetchJSONRaw(peUrl, &peResult)
			if err != nil {
				continue
			}

			nowMs := time.Now().UnixNano() / int64(time.Millisecond)

			if peResult.Body.EndTime < nowMs {
				replayUrl := fmt.Sprintf("http://app-sc.miguvideo.com/vms-match/v5/staticcache/basic/all-view-list/%s/2/miguvideo", match.MgdbId)
				var replayResult PEReplayResp
				_ = fetchJSONRaw(replayUrl, &replayResult)

				replayList := replayResult.Body.ReplayList
				if len(replayList) == 0 {
					replayList = peResult.Body.MultiPlayList.ReplayList
				}

				if len(replayList) == 0 {
					continue
				}

				for _, replay := range replayList {
					if reExcludes.MatchString(replay.Name) {
						continue
					}
					if reReplay.MatchString(replay.Name) {
						timeStr := ""
						if len(peResult.Body.Keyword) >= 12 {
							timeStr = peResult.Body.Keyword[7:]
						}

						preList := peResult.Body.MultiPlayList.PreList
						if len(preList) > 0 {
							lastPre := preList[len(preList)-1]
							if len(lastPre.StartTimeStr) >= 16 {
								timeStr = lastPre.StartTimeStr[11:16]
							}
						}

						competitionDesc := fmt.Sprintf("%s %s %s %s", match.CompetitionName, pkInfoTitle, replay.Name, timeStr)
						m3uLine := fmt.Sprintf("#EXTINF:-1 tvg-id=\"%s\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n${replace}/%s\n",
							pkInfoTitle, competitionDesc, match.CompetitionLogo, groupTitle, competitionDesc, replay.PID)
						appendString(interfaceBak, m3uLine)

						txtLine := fmt.Sprintf("%s,${replace}/%s\n", competitionDesc, replay.PID)
						appendString(interfaceTxtBak, txtLine)
					}
				}
				continue
			}

			liveList := peResult.Body.MultiPlayList.LiveList
			for _, live := range liveList {
				if reHighlights.MatchString(live.Name) || live.StartTimeStr == "" {
					continue
				}

				timeStr := ""
				if len(live.StartTimeStr) >= 16 {
					timeStr = live.StartTimeStr[11:16]
				}

				competitionDesc := fmt.Sprintf("%s %s %s %s", match.CompetitionName, pkInfoTitle, live.Name, timeStr)
				m3uLine := fmt.Sprintf("#EXTINF:-1 tvg-id=\"%s\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n${replace}/%s\n",
					pkInfoTitle, competitionDesc, match.CompetitionLogo, groupTitle, competitionDesc, live.PID)
				appendString(interfaceBak, m3uLine)

				txtLine := fmt.Sprintf("%s,${replace}/%s\n", competitionDesc, live.PID)
				appendString(interfaceTxtBak, txtLine)
			}
		}
		fmt.Printf("PE Date %s completed\n", date)
	}

	os.Rename(interfaceBak, "files/interface.txt")
	os.Rename(interfaceTxtBak, "files/interfaceTXT.txt")

	fmt.Printf("PE update completed in %.2f seconds\n", time.Since(start).Seconds())
	return nil
}