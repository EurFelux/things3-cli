# Issue #6：每周重复任务支持多选星期几 — 设计文档

- 日期：2026-05-31
- Issue：#6 *Enhancement: Support weekday selection for weekly repeating tasks*
- 状态：产品方向已确认，待实现

## 1. 问题与目标

当前 `--repeat=week` 创建的每周重复任务，只能在「锚点日期那天的星期几」重复，无法指定多个星期几。用户的高频诉求：

- 仅工作日（周一~周五）
- 仅周末（周六、周日）
- 指定若干天（如 周一 / 周三 / 周五）

Things 3 的图形界面本身已支持每周重复的星期几多选；这是 CLI 的能力缺口，而非 Things 的限制。

## 2. 范围

- **In scope**：`--repeat=week` 下的多星期几选择，作用于 `add` / `update` / `add-project` / `update-project`。
- **Out of scope**：monthly 的「每月第 N 个周几」、其它 unit 的星期几语义、Things UI 行为。这些属于独立 issue（YAGNI）。

## 3. 用户接口

新增 flag `--repeat-weekday`，挂入现有 `--repeat-*` 家族：

```
things add "Standup" --repeat=week --repeat-weekday=mon,wed,fri
things add "Gym"     --repeat=week --repeat-weekday=weekdays   # 周一~周五
things add "Brunch"  --repeat=week --repeat-weekday=weekends   # 周六、周日
```

规则：

- 接受：缩写 `mon`..`sun`、全名 `monday`..`sunday`、别名 `weekdays`(Mon–Fri) / `weekends`(Sat,Sun)，大小写不敏感。
- 仅在 `--repeat=week` 时有效；与其它 unit 同用直接报错。
- 不传该 flag 时**行为完全不变**（沿用锚点那天的星期几），保证向后兼容。
- 别名与具体值**允许混用**（如 `weekdays,sat`），展开后合并去重。

## 4. 架构与组件改动

| 文件 | 改动 |
|---|---|
| `internal/cli/repeat_flags.go` | `RepeatOptions` 加 `Weekdays []string`；用 `StringSliceVar` 注册（天然支持逗号分隔）；`parseRepeatSpec` 负责解析→校验→去重排序，产出 `[]time.Weekday` 传入 `repeat.Spec` |
| `internal/repeat/repeat.go` | `Spec` 加 `Weekdays []time.Weekday`；`offsetsFor` 在 unit=week 且 weekdays 非空时输出多个 `{"wd":N}`，否则维持现状 |
| `internal/cli/helptext.go` | 三处 `--repeat` 帮助块补充 `--repeat-weekday` 说明 |
| `skills/things/SKILL.md`（+ `../agent-scripts/archived-skills/things/SKILL.md` 镜像） | 按 CLAUDE.md 要求同步 agent 指引 |

星期几编码沿用 Go `time.Weekday()`：`sun=0, mon=1, …, sat=6`；别名 `weekdays=[1,2,3,4,5]`、`weekends=[6,0]`。解析后去重并按数值升序。

## 5. 数据流

```
add/update
  → parseRepeatSpec（新增 weekday 解析 / 校验）
  → repeat.Spec{ …, Weekdays }
  → BuildUpdate → plist 的 "of": [{"wd":N}, …]   ← 唯一实质性变化
  → db.ApplyRepeatRule → UPDATE TMTask.rt1_recurrenceRule
```

写入完全复用现有的直接写库路径（`internal/db/repeat.go`），不引入 URL scheme 改动。

## 6. 唯一的复杂点：`schedule` 模式的 next 计算

- `after-completion`（默认）模式不预先计算下一次实例日期，由 Things 依据 `of` 自行生成 —— 多星期几在此模式下几乎零额外逻辑。
- `--repeat-mode=schedule` 会调用 `nextScheduleDate`（`internal/repeat/repeat.go`），当前只针对单一星期几。多选时需扩展为：「从起始日起，找到第一个落在**任一**选定星期几、且满足 every-N-week 周期的日期」。这是本功能唯一需要新写算法的地方，将单独编写测试覆盖。

## 7. 错误处理与边界

- `--repeat-weekday` 配非 week unit → 报错。
- 无法识别的 token → 报错并列出合法取值。
- 空值（`--repeat-weekday=`）→ 报错。
- 别名与具体值混用 → 允许，展开后合并去重（决策见 §9）。

## 8. 测试策略

- **单元测试**
  - `offsetsFor` / `BuildUpdate`：多星期几生成正确且有序的 `of` 数组。
  - `parseRepeatSpec`：覆盖缩写、全名、别名、别名+具体混用、非法 token、非 week unit 报错。
  - `schedule` 模式 next 计算：多星期几场景。
- **回归保护**：不传 weekday 时 `of` 仍等于 `anchor.Weekday()`（守住 `internal/repeat/repeat_test.go` 现有断言）。
- **真机验证（CLAUDE.md 要求）**：环境已确认具备 —— Things3 已安装、数据库可读写；`THINGS_AUTH_TOKEN` 未设置但**不影响**（repeat 走直接写库，`add` 的 URL scheme 不需要 token）。
  - 步骤：创建临时任务 `things3-cli test weekday`，下 `--repeat=week --repeat-weekday=mon,wed,fri`，在 Things 中确认确实按三天生成实例，随后删除清理。
  - 该步验证「`of` 中放置多个 `wd` 是否真被 Things 接受」——是整个功能的成败点。

## 9. 已确认决策

1. **星期几编码**沿用 Go `time.Weekday()`（sun=0..sat=6）。
2. **别名与具体值混用**：允许，合并去重。
3. **不传 weekday**：保持现状，向后兼容。
4. **写入路径**：复用现有直接写库，不动 URL scheme。

## 10. 风险

- 核心风险：Things 是否按 `of` 中的多个 `wd` 在多个星期几生成实例。→ 由 §8 真机验证消除（环境已具备）。
- 次要风险：`schedule` 模式多星期几的 next 日期算法边界（每 N 周、跨周）。→ 由专门单元测试覆盖。
