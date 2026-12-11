package holiday

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// TypeHoliday 法定节假日
	TypeHoliday = 0
	// TypeWorkday 调休补班工作日
	TypeWorkday = 1
	// TypeWeekend 普通双休日
	TypeWeekend = 2
	// TypeNormal 普通工作日
	TypeNormal = 3
)

const dateLayout = "2006-01-02"

var (
	// ErrInvalidDate 日期格式错误
	ErrInvalidDate = errors.New("日期格式不正确，应为 YYYY-MM-DD")
	// ErrUnsupportedYear 年份超出已维护的节假日数据范围
	ErrUnsupportedYear = errors.New("暂不支持该年份的节假日数据")
)

//go:embed data/*.json
var holidayDataFS embed.FS

// Holiday 描述单日节假日或工作日信息。
type Holiday struct {
	Name    string `json:"name"`
	Date    string `json:"date"`
	Type    int    `json:"type"`
	Summary string `json:"summary"`
}

var (
	holidayMap     map[string]Holiday
	supportedSet   map[int]struct{}
	supportedYears []int
)

func init() {
	holidayMap = make(map[string]Holiday, 256)
	supportedSet = make(map[int]struct{})

	entries, err := fs.ReadDir(holidayDataFS, "data")
	if err != nil {
		panic(fmt.Sprintf("go-holiday: 读取内嵌数据目录失败: %v", err))
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		yearStr := strings.TrimSuffix(entry.Name(), ".json")
		year, err := strconv.Atoi(yearStr)
		if err != nil || len(yearStr) != 4 {
			panic(fmt.Sprintf("go-holiday: 非法年份数据文件名 %q: 应为四位年份（如 2026.json）", entry.Name()))
		}

		raw, err := holidayDataFS.ReadFile("data/" + entry.Name())
		if err != nil {
			panic(fmt.Sprintf("go-holiday: 读取数据文件 %s 失败: %v", entry.Name(), err))
		}

		var items []Holiday
		if err := json.Unmarshal(raw, &items); err != nil {
			panic(fmt.Sprintf("go-holiday: 解析数据文件 %s 失败: %v", entry.Name(), err))
		}

		for _, item := range items {
			holidayMap[item.Date] = item
		}
		supportedSet[year] = struct{}{}
		supportedYears = append(supportedYears, year)
	}

	slices.Sort(supportedYears)
}

func parseAndValidateDate(date string) (time.Time, error) {
	t, err := time.Parse(dateLayout, date)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s", ErrInvalidDate, date)
	}
	if _, ok := supportedSet[t.Year()]; !ok {
		return time.Time{}, fmt.Errorf("%w: %d（当前支持 %d-%d）",
			ErrUnsupportedYear, t.Year(), supportedYears[0], supportedYears[len(supportedYears)-1])
	}
	return t, nil
}

func isWeekend(t time.Time) bool {
	wd := t.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// SupportedYears 返回当前已内置节假日数据的所有年份（升序）。
func SupportedYears() []int {
	out := make([]int, len(supportedYears))
	copy(out, supportedYears)
	return out
}

// GetHoliday 查询指定日期（格式 YYYY-MM-DD）的完整节假日/工作日信息。
func GetHoliday(date string) (*Holiday, error) {
	t, err := parseAndValidateDate(date)
	if err != nil {
		return nil, err
	}

	if item, exists := holidayMap[date]; exists {
		cp := item
		return &cp, nil
	}

	if isWeekend(t) {
		return &Holiday{
			Name:    "双休",
			Date:    date,
			Type:    TypeWeekend,
			Summary: "双休",
		}, nil
	}

	return &Holiday{
		Name:    "工作日",
		Date:    date,
		Type:    TypeNormal,
		Summary: "工作日",
	}, nil
}

// IsHoliday 判断指定日期（YYYY-MM-DD）是否为节假日。
// isInclude 为 true 时包含普通双休日，为 false 时仅统计国务院公布的法定节假日。
func IsHoliday(date string, isInclude bool) (bool, error) {
	info, err := GetHoliday(date)
	if err != nil {
		return false, err
	}
	if info.Type == TypeHoliday {
		return true, nil
	}
	if isInclude && info.Type == TypeWeekend {
		return true, nil
	}
	return false, nil
}

// IsWeekday 判断指定日期（YYYY-MM-DD）是否为工作日（包含因法定节假日调休需要补班的周末）。
func IsWeekday(date string) (bool, error) {
	info, err := GetHoliday(date)
	if err != nil {
		return false, err
	}
	return info.Type == TypeNormal || info.Type == TypeWorkday, nil
}

// IsWorkday 为 IsWeekday 的语义化别名，判断指定日期是否为工作日（含调休补班日）。
func IsWorkday(date string) (bool, error) {
	return IsWeekday(date)
}
