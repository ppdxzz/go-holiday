package holiday

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSupportedYears(t *testing.T) {
	years := SupportedYears()
	want := []int{2024, 2025, 2026, 2027}
	if !slices.Equal(years, want) {
		t.Fatalf("SupportedYears() = %v，期望 %v", years, want)
	}

	// 验证返回的是防御性副本，外部修改不应影响包内状态
	years[0] = 1999
	if SupportedYears()[0] != 2024 {
		t.Fatal("SupportedYears() 应返回副本，不应受外部切片修改影响")
	}
}

func TestGetHolidayReturnsDefensiveCopy(t *testing.T) {
	info, err := GetHoliday("2026-02-14")
	if err != nil {
		t.Fatalf("GetHoliday(2026-02-14) 返回意外错误: %v", err)
	}
	info.Name = "被修改"
	info.Type = TypeHoliday

	again, err := GetHoliday("2026-02-14")
	if err != nil {
		t.Fatalf("再次调用 GetHoliday(2026-02-14) 返回意外错误: %v", err)
	}
	if again.Name != "调休" || again.Type != TypeWorkday {
		t.Fatalf("GetHoliday() 应返回副本，不应被调用方修改污染内部数据，实际得到 %+v", again)
	}
}

func TestEmbeddedDataIntegrity(t *testing.T) {
	entries, err := fs.ReadDir(holidayDataFS, "data")
	if err != nil {
		t.Fatalf("读取内嵌数据目录失败: %v", err)
	}

	seen := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		yearStr := strings.TrimSuffix(entry.Name(), ".json")
		fileYear, err := strconv.Atoi(yearStr)
		if err != nil || len(yearStr) != 4 {
			t.Fatalf("非法年份文件名 %s: 应为四位年份", entry.Name())
		}

		raw, err := holidayDataFS.ReadFile("data/" + entry.Name())
		if err != nil {
			t.Fatalf("读取数据文件 %s 失败: %v", entry.Name(), err)
		}

		var items []Holiday
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatalf("解析数据文件 %s 失败: %v", entry.Name(), err)
		}
		if len(items) == 0 {
			t.Fatalf("数据文件 %s 不应为空", entry.Name())
		}

		for _, item := range items {
			parsed, err := time.Parse(dateLayout, item.Date)
			if err != nil {
				t.Errorf("%s: 非法日期 %q: %v", entry.Name(), item.Date, err)
				continue
			}
			if parsed.Year() != fileYear {
				t.Errorf("%s: 日期 %s 与文件名年份 %d 不一致", entry.Name(), item.Date, fileYear)
			}
			if prev, dup := seen[item.Date]; dup {
				t.Errorf("发现重复日期 %s（同时出现在 %s 和 %s）", item.Date, prev, entry.Name())
			}
			seen[item.Date] = entry.Name()

			if item.Type != TypeHoliday && item.Type != TypeWorkday {
				t.Errorf("%s: 日期 %s 的类型值 %d 非法（数据文件仅允许 0 或 1）", entry.Name(), item.Date, item.Type)
			}
			if item.Type == TypeWorkday && !isWeekend(parsed) {
				t.Errorf("%s: 调休补班日 %s（%s）不是周末", entry.Name(), item.Date, parsed.Weekday())
			}
			if item.Name == "" || item.Summary == "" {
				t.Errorf("%s: 日期 %s 缺少 name 或 summary 字段", entry.Name(), item.Date)
			}
		}
	}
}

func TestIsHolidayAndIsWeekday(t *testing.T) {
	tests := []struct {
		name               string
		date               string
		wantHolidayInclude bool // IsHoliday(date, true)
		wantHolidayOnly    bool // IsHoliday(date, false)
		wantWorkday        bool // IsWeekday(date) / IsWorkday(date)
		wantType           int
	}{
		// 2024
		{"2024 元旦", "2024-01-01", true, true, false, TypeHoliday},
		{"2024 普通周六", "2024-01-06", true, false, false, TypeWeekend},
		{"2024 普通工作日", "2024-01-08", false, false, true, TypeNormal},
		{"2024 春节调休周日", "2024-02-04", false, false, true, TypeWorkday},
		{"2024 国庆节", "2024-10-01", true, true, false, TypeHoliday},

		// 2025
		{"2025 元旦", "2025-01-01", true, true, false, TypeHoliday},
		{"2025 春节调休周日", "2025-01-26", false, false, true, TypeWorkday},
		{"2025 除夕春节", "2025-01-28", true, true, false, TypeHoliday},
		{"2025 春节调休周六", "2025-02-08", false, false, true, TypeWorkday},
		{"2025 劳动节调休周日", "2025-04-27", false, false, true, TypeWorkday},
		{"2025 劳动节", "2025-05-05", true, true, false, TypeHoliday},
		{"2025 端午节", "2025-06-02", true, true, false, TypeHoliday},
		{"2025 国庆中秋调休", "2025-09-28", false, false, true, TypeWorkday},
		{"2025 国庆中秋最后一天", "2025-10-08", true, true, false, TypeHoliday},
		{"2025 国庆中秋补班周六", "2025-10-11", false, false, true, TypeWorkday},

		// 2026
		{"2026 元旦", "2026-01-01", true, true, false, TypeHoliday},
		{"2026 元旦调休周日", "2026-01-04", false, false, true, TypeWorkday},
		{"2026 春节补班周六", "2026-02-14", false, false, true, TypeWorkday},
		{"2026 春节9天首日", "2026-02-15", true, true, false, TypeHoliday},
		{"2026 春节9天末日", "2026-02-23", true, true, false, TypeHoliday},
		{"2026 春节补班周六2", "2026-02-28", false, false, true, TypeWorkday},
		{"2026 劳动节", "2026-05-05", true, true, false, TypeHoliday},
		{"2026 劳动节调休周六", "2026-05-09", false, false, true, TypeWorkday},
		{"2026 端午节", "2026-06-19", true, true, false, TypeHoliday},
		{"2026 国庆调休周日", "2026-09-20", false, false, true, TypeWorkday},
		{"2026 中秋节", "2026-09-25", true, true, false, TypeHoliday},
		{"2026 国庆节", "2026-10-07", true, true, false, TypeHoliday},
		{"2026 国庆调休周六", "2026-10-10", false, false, true, TypeWorkday},
		{"2026 普通周五", "2026-12-11", false, false, true, TypeNormal},
		{"2026 普通周六", "2026-12-12", true, false, false, TypeWeekend},

		// 2027
		{"2027 元旦", "2027-01-01", true, true, false, TypeHoliday},
		{"2027 春节调休周日", "2027-01-31", false, false, true, TypeWorkday},
		{"2027 春节除夕", "2027-02-05", true, true, false, TypeHoliday},
		{"2027 春节初八", "2027-02-13", true, true, false, TypeHoliday},
		{"2027 春节调休周日2", "2027-02-14", false, false, true, TypeWorkday},
		{"2027 清明节", "2027-04-05", true, true, false, TypeHoliday},
		{"2027 劳动节", "2027-05-05", true, true, false, TypeHoliday},
		{"2027 劳动节调休周六", "2027-05-08", false, false, true, TypeWorkday},
		{"2027 端午节单休", "2027-06-09", true, true, false, TypeHoliday},
		{"2027 中秋节单休", "2027-09-15", true, true, false, TypeHoliday},
		{"2027 国庆调休周日", "2027-09-26", false, false, true, TypeWorkday},
		{"2027 国庆节", "2027-10-07", true, true, false, TypeHoliday},
		{"2027 国庆调休周六", "2027-10-09", false, false, true, TypeWorkday},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotInc, err := IsHoliday(tt.date, true)
			if err != nil || gotInc != tt.wantHolidayInclude {
				t.Errorf("IsHoliday(%s, true) = (%v, %v)，期望 (%v, nil)", tt.date, gotInc, err, tt.wantHolidayInclude)
			}

			gotOnly, err := IsHoliday(tt.date, false)
			if err != nil || gotOnly != tt.wantHolidayOnly {
				t.Errorf("IsHoliday(%s, false) = (%v, %v)，期望 (%v, nil)", tt.date, gotOnly, err, tt.wantHolidayOnly)
			}

			gotWd, err := IsWeekday(tt.date)
			if err != nil || gotWd != tt.wantWorkday {
				t.Errorf("IsWeekday(%s) = (%v, %v)，期望 (%v, nil)", tt.date, gotWd, err, tt.wantWorkday)
			}

			gotWorkday, err := IsWorkday(tt.date)
			if err != nil || gotWorkday != tt.wantWorkday {
				t.Errorf("IsWorkday(%s) = (%v, %v)，期望 (%v, nil)", tt.date, gotWorkday, err, tt.wantWorkday)
			}

			info, err := GetHoliday(tt.date)
			if err != nil {
				t.Fatalf("GetHoliday(%s) 返回意外错误: %v", tt.date, err)
			}
			if info.Type != tt.wantType {
				t.Errorf("GetHoliday(%s).Type = %d，期望 %d", tt.date, info.Type, tt.wantType)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	if _, err := IsHoliday("2026/01/01", true); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("非法格式 2026/01/01 期望返回 ErrInvalidDate，实际得到 %v", err)
	}
	if _, err := IsHoliday("not-a-date", false); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("非法格式 not-a-date 期望返回 ErrInvalidDate，实际得到 %v", err)
	}
	if _, err := IsHoliday("2023-10-01", true); !errors.Is(err, ErrUnsupportedYear) {
		t.Errorf("不支持年份 2023 期望返回 ErrUnsupportedYear，实际得到 %v", err)
	}
	if _, err := IsWeekday("2030-01-01"); !errors.Is(err, ErrUnsupportedYear) {
		t.Errorf("不支持年份 2030 期望返回 ErrUnsupportedYear，实际得到 %v", err)
	}
}
