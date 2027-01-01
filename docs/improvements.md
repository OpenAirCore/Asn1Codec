# 五阶段改进验证记录

每个阶段独立提交。

## 阶段一：异常输入和解码资源边界

- 新增累计分配、元素数和嵌套深度预算；open type 子缓冲区共享预算。
- 生成的所有 Decode 入口实施深度限制，输入控制的列表分配按实际元素大小收费。
- 拒绝整数长度为零、超过八字节和 int64 溢出；修正 UPER 非法 offset 和固定值校验。
- BER 截断、溢出长度、indefinite length 和截断 OID 不再静默成功或 panic。
- 未知 IE 消费并保留完整 payload；截断扩展和未设置 CHOICE 不再返回成功。
- 同步当前生成器的三套产物，包含之前缺失的 typed extension container 修复。

验证：`go test ./runtime/goruntime ./generator ./test/go/... ./utils/go/ngaputils` 全通过。
通用 BER、任意 ASN.1 构造及分配预算由单元测试验证。

## 阶段二：PER 扩展及分片一致性

- AST 区分普通 extension addition 与显式 `[[...]]` 扩展组。
- 扩展 bitmap 使用 X.691 11.9.3.4 的 n-1 长度；扩展组先按 SEQUENCE 编码再包装 open type。
- 命名/内联 INTEGER、OCTET STRING、BIT STRING 共享扩展约束规则。
- SEQUENCE OF 的命名类型和字段使用共享列表实现，支持 16K/64K 分片及 APER 对齐。
- 固定 pigeon v1.3.0 重新生成解析器，同步三套 codec。

新增生成后编译运行测试，验证参考字节：UPER flat=`c0406000`、group=`c0407000`，
APER flat=`c0400180`、group=`c04001c0`；包含内联/命名一致性和 16383/16384/16385/65536 列表测试。
`go test ./generator ./runtime/goruntime ./test/go/... ./utils/go/ngaputils` 全通过。
新增实际 RRC RadioBearerConfig 扩展组回归测试。

## 阶段三：生成完整性和可重复构建

- 文件切换保存独立源行，回到 constants 文件不会覆盖旧定义；新增交错常量回归测试。
- 生成器不修改调用方 AST；拒绝冲突定义（相同规范的完全一致重复定义允许去重）。
- 默认严格拒绝未支持构造；`-allow-unsupported` 显式生成返回 ErrUnsupported 的路径，
  三套规范现存例外记录在 `gen/go/capabilities.json`，不再静默丢字段。
- 实现顶层 SEQUENCE OF 匿名 CHOICE/SEQUENCE 元素，修复 CellsTriggeredList/RateMatchPatternGroup。
- 无标记输入使用严格模块解析，空输入、垃圾输入、缺失 END 拒绝接受。
- pigeon 固定 v1.3.0；Go 最低版本更新至 1.24。
- 新生成流程先在临时目录生成、overlay 编译测试，成功后逐文件原子替换，不先删除旧目录。
  `--check` 只比较、不写入，发现未预期旧文件会停止而不删除。
- TestGenerateAndCompile 现在真正编译生成代码且检查 gofmt 返回值。

验证：全量 `go test ./...` 通过；`python3 tools/regenerate.py --check` 报告三套 codec 无漂移。
此阶段没有声称完成通用跨模块 linker；冲突定义报错，外部导入仍要求文件内可解析。

## 阶段四：typed/raw 编辑语义与协议校验

- CONTAINING typed 值存在时优先重新编码，避免旧 raw 覆盖修改；显式 Set<Field>Raw 清空 typed 值，
  选择透传。生成复制输入/输出的字段专用访问器、Use<Field>Typed 和内层 DecodeError 查询方法。
- 内层解码失败不暴露半解码对象，保留 raw 和可查询错误。
- `utils/go/ngaputils` 改用生成接口，不再使用 reflect/unsafe；非指针输入返回错误而非 panic。
- 扩展组已知字段使用 typed 编码，未知 payload 仍保留；复用对象解码时清除旧 presence。
- 生成独立 Validate：检查 mandatory IE、重复 ID、ID/value 一致性、nil 值及 criticality。
  wire Decode 保持可透传；应用按需显式调用 Validate。
- UseTypedExtensions 可显式清除整个扩展区域 raw，不丢弃未知 open-type payload。

验证：包含“解码→修改→编码”、raw 透传、内层错误查询及 nil/重复/mandatory 的回归测试；
`go test ./...` 全通过；新增 edited-extension 回归测试。

API 注意：严格校验是新增独立入口，不在 Decode 中自动拒绝未知扩展；
CONTAINING 已成功解码后要完全照原字节透传，应显式调用 Set<Field>Raw(Get<Field>Raw())。

## 阶段五：性能与持续验证

- 关闭日志时先检查 slog.Enabled，不格式化参数；新增 Stringer 调用次数回归测试。
- 新增带输入校验和预算的 ReadBytes/WriteBytes，覆盖所有 0..7 bit 起始对齐。
- OCTET STRING 和 BIT STRING 采用字节批量路径；bit string 分片使用容量增长，不再逐片复制完整前缀。
- 增加原语及 NGAP 消息级 Benchmark、原语及 NGAP Fuzz 入口。
- make verify 串联测试/vet/race/无漂移；make fuzz 和 make bench 可重复运行。
- 修正生成器兼容路径的不可达代码；生成过程使用新解析器 overlay 构建 CLI，避免先用旧解析器生成。
- 修复 generate.sh 执行权限，更新最低版本、支持边界和 raw/typed API 文档。

同一 QEMU amd64 / Go 1.26.3 环境，200ms、两次测量：

| 指标 | 修改前 | 修改后 |
| --- | --- | --- |
| 默认 WARN 日志原语 | 1426–1516 ns，288 B，7 allocs | 513–601 ns，200 B，5 allocs |
| BIT STRING 512 KiB 解码 | 25.3–28.8 ms，17.56 MB | 4.13–4.36 ms，3.25 MB |
| OCTET STRING 64 KiB 解码 | 0.69–0.76 ms | 0.053–0.057 ms |
| 小型 NGAP Release 解码+编码 | 22.3–22.5 μs，6256 B | 21.5–22.7 μs，6272 B |

不把微基准收益外推为所有消息吞吐收益；小消息基本持平，分配略增。
模糊测试运行 15s、4 workers：原语 172955 次，NGAP 82911 次，无 panic。
未知 ID=65000 的 IE 插在已知 IE 之前，回编码仍逐字节一致。

### 提交顺序

1. `20f0646a`：异常输入与解码资源边界。
2. `cf3e8e4b`：PER 扩展和列表分片。
3. `e205503e`：生成完整性和可重复构建。
4. `39b284f7`：typed/raw 编辑及语义校验。
5. 性能、Fuzz、持续验证（本记录所在提交）。

验证边界：单元测试不代替自定义 ASN.1 schema 的完整覆盖、Go 预算和并发测试；
保留的私有 IE、通用形式参数及 OBJECT IDENTIFIER 未支持路径见 capabilities.json。
