<div align="center">
  <h1>go-holiday</h1>
  <p>轻量级中国法定节假日与工作日判断 Go 工具库，基于 <code>//go:embed</code> 内置数据，零外部依赖、开箱即用。</p>
  <p>
    <a href="https://go.dev/"><img src="https://img.shields.io/github/go-mod/go-version/ppdxzz/go-holiday?style=flat&logo=go&logoColor=white&color=00ADD8" alt="Go Version"></a>
    <a href="https://github.com/ppdxzz/go-holiday/tags"><img src="https://img.shields.io/github/v/tag/ppdxzz/go-holiday?style=flat&label=Version&color=0969DA" alt="Version"></a>
    <a href="https://github.com/ppdxzz/go-holiday/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ppdxzz/go-holiday/ci.yml?style=flat&label=CI" alt="CI"></a>
    <a href="./LICENSE"><img src="https://img.shields.io/github/license/ppdxzz/go-holiday?style=flat&label=License&color=orange" alt="License"></a>
  </p>
</div>

## 特性

- **权威数据源**：依据国务院办公厅每年发布的《部分节假日安排的通知》维护，目前已完整支持 **2024 – 2027 年**。
- **开箱即用**：使用 Go 标准库 `//go:embed` 将年度 JSON 内嵌至包中，外部项目 `go get` 引入或编译成单文件部署均无需携带外部文件。
- **精准区分**：完整支持法定节假日、调休补班工作日、普通双休日与普通工作日的判断；超出已维护年份时返回明确错误，避免静默误判。
- **零第三方依赖**：仅依赖 Go 标准库，兼容 Go `1.22` 及以上版本。

## 安装

```shell
go get -u github.com/ppdxzz/go-holiday/holiday
```

## 快速开始

```go
package main

import (
	"fmt"

	"github.com/ppdxzz/go-holiday/holiday"
)

func main() {
	date := "2026-02-14" // 2026年春节调休补班（周六）

	// 判断是否为节假日（isInclude=true 包含普通双休）
	isHolidayIncludeWeekend, err := holiday.IsHoliday(date, true)
	if err != nil {
		fmt.Println(err)
		return
	}

	// 仅判断是否为国务院公布的法定节假日（不包含普通双休）
	isStatutoryHoliday, _ := holiday.IsHoliday(date, false)

	// 判断是否为工作日（包含调休补班的周末；IsWeekday 与 IsWorkday 等价）
	isWorkday, _ := holiday.IsWorkday(date)

	// 查询单日完整详情
	info, _ := holiday.GetHoliday(date)

	fmt.Printf("当前支持年份：%v\n", holiday.SupportedYears())
	fmt.Printf("%s 是否节假日（含双休）：%t\n", date, isHolidayIncludeWeekend)
	fmt.Printf("%s 是否法定节假日：%t\n", date, isStatutoryHoliday)
	fmt.Printf("%s 是否工作日（含调休）：%t\n", date, isWorkday)
	fmt.Printf("%s 详情：name=%s, type=%d, summary=%s\n", date, info.Name, info.Type, info.Summary)
}
```

运行输出：

```text
当前支持年份：[2024 2025 2026 2027]
2026-02-14 是否节假日（含双休）：false
2026-02-14 是否法定节假日：false
2026-02-14 是否工作日（含调休）：true
2026-02-14 详情：name=调休, type=1, summary=春节调休
```

## API 说明

| 函数 | 说明 |
| --- | --- |
| `IsHoliday(date string, isInclude bool) (bool, error)` | 判断指定日期（`YYYY-MM-DD`）是否为节假日；`isInclude=true` 包含普通双休，`false` 仅判断法定节假日 |
| `IsWeekday(date string) (bool, error)` | 判断是否为工作日（含调休补班的周末） |
| `IsWorkday(date string) (bool, error)` | `IsWeekday` 的语义化别名 |
| `GetHoliday(date string) (*Holiday, error)` | 获取指定日期的完整信息（`Name`、`Date`、`Type`、`Summary`） |
| `SupportedYears() []int` | 返回当前内置数据的所有年份（升序） |

### `Holiday.Type` 枚举值

| 常量 | 值 | 含义 |
| --- | --- | --- |
| `holiday.TypeHoliday` | `0` | 法定节假日 |
| `holiday.TypeWorkday` | `1` | 调休补班工作日 |
| `holiday.TypeWeekend` | `2` | 普通双休日 |
| `holiday.TypeNormal` | `3` | 普通工作日 |

### 错误类型

- `holiday.ErrInvalidDate`：日期格式不是合法的 `YYYY-MM-DD`
- `holiday.ErrUnsupportedYear`：日期年份超出当前内置支持范围（`2024 – 2027`）

## 支持年份与数据维护

数据按年份存放在 `holiday/data/{year}.json` 中，仅需维护国务院公布的法定节假日（`type: 0`）与调休补班日（`type: 1`），普通双休由程序自动计算。后续新增年份只需放入新的 `{year}.json` 文件即可自动生效。

- **2024**：国办发明电〔2023〕7号
- **2025**：国办发明电〔2024〕12号
- **2026**：国办发明电〔2025〕7号
- **2027**：国办发明电〔2026〕10号

## 开源协议

本项目基于 [Apache License 2.0](./LICENSE) 协议开源。
