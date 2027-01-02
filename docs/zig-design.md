# Zig 编解码库生成方案

## 1. 目标与边界

- 目标：为现有 9 套 3GPP 规范生成纯 Zig 编解码库：
  - `rrc_4g`（UPER）
  - `rrc_5g`（UPER）
  - `ngap`（APER）
  - `s1ap`（APER）
  - `f1ap`（APER）
  - `xnap`（APER）
  - `e1ap`（APER）
  - `lpp`（UPER）
  - `nrppa`（APER）
- 生成代码与 Go 版本保持**线格式兼容**：同一消息编码结果一致，能互相解码。
- 功能对齐 Go 生成代码的核心部分：
  - UPER / APER 编解码
  - `Validate()` 语义校验
  - OPTIONAL / DEFAULT / 扩展标记与未知扩展保留
  - open type / CONTAINING 的 typed 与 raw 透传语义
  - 资源上限与诊断上下文
- 第一阶段不纳入：
  - BER 生成（与 Go 生成器现状一致，BER 仅作为独立运行时能力，后续再评估）
  - JSON 序列化/反序列化（Go 的 JSON 主要用于测试互操作，可作为后续增量能力）
  - Zig 原生 ASN.1 解析器

## 2. 总体架构

### 推荐方案：复用 Go 前端，新增 Zig 后端

```
asn1files/*.asn1
        │
        ▼
parser/ + ast/（复用，不改解析逻辑）
        │
        ▼
shared semantic 解析（协议公共语义）
        │
   ┌────┴────┐
   ▼         ▼
generator/semantic  generator/gogen  generator/ziggen
(Go 后端)   (Zig 后端)
   │         │
   ▼         ▼
gen/go/...  gen/zig/...  ──► runtime/zigruntime（纯 Zig 运行时）
```

理由：

1. 现有解析器、AST、3GPP 协议语义已经过 9 套规范验证，包括对象类、对象集、IE 集合、参数化容器、表约束等复杂构造。
2. 生成阶段使用 Go 工具链不影响消费端：生成的 Zig 代码和 Zig runtime 不依赖 Go。
3. 避免在 Zig 中重新实现解析器造成两套前端语义漂移。

不推荐第一阶段用 Zig 重写解析器或生成器；如后续希望分发单二进制 Zig 工具，可让 Zig 工具读取现有 `gen/ast/*.json`，放在后续阶段。

### 共享语义层

现有 `generator` 中有一部分与 Go 语法无关、但承载协议语义的逻辑：

- 对象类 / 对象集 / IE 字段解析
- 参数化容器与表约束展开
- 内联 IE 集合类型与容器类型推导
- 扩展字段布局、未知扩展处理
- 常量与 typed value 常量
- open type / CONTAINING 的 typed/raw 语义
- 校验规则与 unsupported 构造判定

已将纯解析与决策逻辑抽到 `generator/semantic`，由 `generator/gogen` 与 `generator/ziggen` 两个后端包共同使用；根包 `generator` 仅保留公共 API 门面。

## 3. Zig 后端设计

### 3.1 CLI 与产物

- `cmd/asn1c` 增加 `-lang go|zig`，默认 `go`，保持现有行为。
- 现有 `-encoding`、`-pkg`、`-allow-unsupported` 对 Zig 后端同样生效。
- Zig 产物布局：

```
gen/zig/<pkg>/
  root.zig                 # 包入口：导出所有公开类型、默认编码、encode/decode 辅助函数
  types/<TypeName>.zig     # 每个 ASN.1 类型一个文件
  zzz_constants.zig        # 共享常量、值常量、别名
  zzz_helpers.zig          # 包内辅助类型与 open type/IE 辅助
```

- 每个类型文件按实际依赖 `@import` 其他类型文件，循环类型引用采用直接双向导入（Zig 支持文件级循环导入，只要求值布局本身不成环）。
- 类型文件不生成大而全的单文件，避免 RRC 数千类型集中在一个超大的 Zig 文件中导致编译时间和增量分析变差。
- `root.zig` 统一 re-export，调用方只需要 `@import("ngap")` 这样的包级入口。
- 预生成结果提交到仓库，与 `gen/go` 一致；Zig 消费方不需要安装 Go。
- `build.zig` / `build.zig.zon` 提供模块：
  - `zigruntime`
  - `ngap`、`s1ap`、`f1ap`、`xnap`、`e1ap`、`lpp`、`nrppa`、`rrc_4g`、`rrc_5g`
  - `zig build test`

工具链固定为当前环境安装的 Zig `0.17.1`（`minimum_zig_version`），`std` API 适配集中在 runtime 内。

### 3.2 命名规则

- 类型名：UpperCamelCase，非法字符转换并做冲突检测。
- 字段名 / union 变体名：snake_case。
- 常量：保留语义前缀，统一可读的 Zig 命名；Zig 关键字使用 `@"..."` 转义，禁止静默丢失原名。
- 生成器对转换后的重名在生成阶段报错，而不是生成无法编译或语义错误的代码。
- 每个协议在 `root.zig` 中提供 `pub const default_encoding: runtime.Encoding = .uper/.aper;`。

### 3.3 ASN.1 到 Zig 类型映射

| ASN.1 构造 | Zig 表示 |
|---|---|
| BOOLEAN | `bool` |
| NULL | `void` |
| INTEGER | 命名 `i64` 别名 + 常量；named number 映射为常量 |
| ENUMERATED | 闭合集合用 `enum(u8)`；可扩展集合用可扩展 enum 或整型别名，确保未知扩展值可往返 |
| OCTET STRING | `[]u8`（解码结果由 allocator 拥有） |
| BIT STRING | `runtime.BitString { data: []u8, bit_len: usize }` |
| SEQUENCE / SET | `struct` |
| CHOICE | `union(enum)`，扩展项与未知扩展作为单独变体 |
| SEQUENCE OF / SET OF | `[]T` |
| OPTIONAL | `?T`；处于递归环上的字段使用 `?*T` |
| DEFAULT | 带默认值的字段，编码时按默认值规则省略 |
| open type / CONTAINING | 生成专用包装类型，保留 typed value 与 raw 覆盖能力 |

补充约束：

- 生成器对类型依赖做 SCC / 递归分析，只有真正参与递归环的字段改为指针，避免所有可选字段都堆分配。
- `OPTIONAL SEQUENCE OF` 必须区分 `null`（未出现）与长度为 0 的切片（出现但为空）。
- CHOICE 采用 tagged union，比 Go 当前 `Present` 字段 + 多可选指针的形态更安全；编码时按变体写 wire index。
- 未知扩展保留字段沿用 Go 语义：`unknown_extension_payloads` 与 `unknown_extension_raw`，编解码时优先保证未知数据可原样重编码。

## 4. Zig Runtime 设计

目录建议：

```
runtime/zigruntime/
  root.zig          # 公共 API 门面，re-export 各内部模块
  types.zig         # Error、Encoding、Limits、Options、Diagnostic、BitString
  bit_util.zig      # 位读写、分片长度、二补码、路径辅助
  encoder.zig       # Encoder 与 UPER/APER 编码原语
  decoder.zig       # Decoder 与 UPER/APER 解码原语
  list.zig          # encodeList / decodeList
  api.zig           # Decoded(T)、encodeAlloc/encodeInto、decodeOwned/decodeWithArena/decodeWithAllocator
  tests.zig         # 运行时单元测试
```

### 4.1 核心 API

运行时类型：

```zig
pub const Encoding = enum { uper, aper };

pub const Limits = struct {
    max_allocated_bytes: usize = 64 << 20,
    max_elements: usize = 1 << 20,
    max_depth: usize = 128,
};

pub const DecodeOptions = struct {
    encoding: ?Encoding = null,
    limits: Limits = .{},
    validate_after_decode: bool = false, // 解码后自动执行 validate()
    require_full_input: bool = false,   // 拒绝多余的整字节尾随输入
    require_zero_padding: bool = false, // 拒绝非零尾随/padding bits
};

pub const EncodeOptions = struct {
    encoding: ?Encoding = null,
    initial_capacity: usize = 0,          // encodeAlloc 输出容量提示
    scratch_allocator: ?Allocator = null, // encodeInto 临时编码器回退分配器
};

pub const Error = error{
    OutOfMemory,
    BufferUnderflow,
    BufferOverflow,
    TrailingData,
    ConstraintViolation,
    ResourceLimit,
    InvalidEnum,
    Unsupported,
};

pub const Diagnostic = struct {
    // present, direction, encoding, type_name, path, list_index, ie_id,
    // criticality, procedure_code, bit_pos, remaining_bits, code
};
```

SEQUENCE / CHOICE / IE 等生成类型提供统一方法：

```zig
// 低层接口：由调用方准备 Encoder / Decoder
pub fn encode(self: *const Self, b: *runtime.Encoder) runtime.Error!void;
pub fn decode(b: *runtime.Decoder) runtime.Error!Self;
pub fn validate(self: *const Self) runtime.Error!void;

// 高层接口：默认推荐入口
pub fn encodeAlloc(self: *const Self, allocator, options, diag) runtime.Error![]u8;
pub fn encodeInto(self: *const Self, out: []u8, options, diag) runtime.Error!usize;
pub fn decodeOwned(backing_allocator, input, options, diag) runtime.Error!runtime.Decoded(Self);
pub fn decodeWithArena(arena: *std.heap.ArenaAllocator, input, options, diag) runtime.Error!Self;
pub fn decodeWithAllocator(allocator, input, options, diag) runtime.Error!Self;
```

- `encodeInto` 直接写入调用方缓冲区；内部 8 KiB 栈 scratch 覆盖常见 open type / CONTAINING / extension group 临时编码，不足时回退到 `options.scratch_allocator` 或 page allocator；输出缓冲区不足返回 `error.BufferOverflow`。
- `decodeOwned` 返回 `Decoded(T)`，内部 arena 统一持有嵌套分配，`deinit()` 一次释放；`decodeWithArena` 使用调用方 arena，可在消息间 `arena.reset(.retain_capacity)` 复用。
- `decodeWithAllocator` 使用调用方 allocator 解码，嵌套分配的生命周期由调用方管理（通常传入 arena allocator）。
- 兼容别名：`decodeOwnedWithArena`（等价于 `decodeWithArena`）、`decodeInto`（等价于 `decodeWithAllocator`）。
- 低层 `Encoder` 提供 `initCapacity`、`initBufferWithAllocator`、`initBuffer`、`reset`、`ensureCapacity`、`bytes`，供协议栈热路径复用缓冲区；`initFixed` 保留为 `initBuffer` 兼容别名；fixed buffer 编码器调用 `toOwnedSlice` 返回 `error.Unsupported`。
- 生成类型还提供 raw/typed 访问器；`set<Field>Raw(data)` / `setContainingRaw(data)` 只修改状态，返回 `void`。
- ENUMERATED 映射为 `enum(i64)`；可扩展枚举使用带 `_` 的非穷尽枚举保留未知扩展值；匿名内联枚举在所属生成文件中生成局部命名枚举类型。
- 包级 `root.zig` 只公开类型、常量、`runtime` 与 `codec` 子命名空间；`codec.zig` 提供 camelCase 公共函数（`codec.encode<Type>` / `decode<Type>` / `validate<Type>`），并为简单类型提供统一高层命名空间（如 `codec.ProtocolIE_ID.encodeAlloc(...)`）。由于简单类型保持 `i64` / 枚举 / 切片别名以兼容生成字段布局，不改为 wrapper struct，统一 API 通过 `codec.<Type>` 命名空间明确提供；`_internal.zig` 保留内部 snake_case 别名供生成代码使用。
- 内联枚举类型嵌套在所属 SEQUENCE/CHOICE 类型内部（如 `Owner.FieldEnum`），避免污染文件顶层命名空间；简单类型文件按需保留实际使用的 import。

### 4.2 编码规则与零开销

- `encode` / `decode` 内部按 `comptime encoding: Encoding` 特化 UPER / APER 实现，包级入口先按 `options.encoding`（默认 `default_encoding`）分发一次。
- 运行时不得依赖全局可变状态：没有全局 logger、没有全局 decode budget；每个 Encoder/Decoder 实例独立，天然线程安全。
- 输入不可信时的强制约束：
  - 所有位读取先检查剩余位数；
  - 长度、元素数和分配前先调用预算检查，防止输入控制的超大 `make`/切片分配；
  - open type 子缓冲区共享父解码预算；
  - 整数运算避免悄无声息的溢出/回绕；非法输入返回错误，不使用 `unreachable`。

### 4.3 诊断与错误

- Zig 错误返回 `error` 联合，同时把上下文写入调用方提供的 `Diagnostic`。
- 生成代码在字段、列表元素、IE 和 CHOICE 分支处补充类型名、路径、下标、IE ID、procedureCode、criticality，以及 `bit_pos` / `remaining_bits`。
- 诊断使用固定上界存储，错误路径不额外分配，也不输出完整 IE/NAS 载荷。
- 对外契约按“错误类别 + 诊断字段”对齐 Go，不要求错误文本逐字一致；`errors` 语义通过 Zig 的 error 值直接判断。
- `validate()` 保持与 wire `Decode()` 分离，供 mandatory IE、重复 IE、ID/value、criticality 等校验使用。

### 4.4 兼容性语义

需要专门验证并保持一致的细节：

1. APER 对齐规则、长度分片、extension bitmap 与 normally small length。
2. 扩展添加字段的位图、未知扩展 raw bits 的保存与重编码。
3. open type / CONTAINING 已成功解码时优先使用 typed value 重新编码，显式 raw 设置时原样透传。
4. 解码内层失败时保留错误状态，且不把错误数据当成成功 typed value。
5. unsupported 构造默认在生成阶段拒绝；显式 `-allow-unsupported` 时返回 `error.Unsupported`，并生成 Zig 侧能力清单（对应 `gen/go/capabilities.json`）。

## 5. 验证策略

1. **运行时单测**：将 Go `runtime/goruntime` 中原语、bit buffer、UPER/APER、BitString、限制等测试逻辑移植为 Zig 测试，作为最底层基线。
2. **生成器单测**：针对简单 ASN.1 模块验证生成源码可编译、命名稳定、类型映射符合预期。
3. **跨语言线格式一致性**：
   - 复用 `test/go/{ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa,rrc}` 的输入十六进制样本；
   - 生成共享测试向量（输入字节、Go 解码后规范重编码字节、关键字段期望）；
   - Zig 解码后重编码与 Go 规范编码逐字节比较，并检查关键字段和未知扩展保留；
   - 增加 Go ↔ Zig 差分测试/模糊测试，畸形输入只允许返回受控错误，不允许 panic/UB。
5. **安全与资源限制**：复用 Go 的恶意输入、深度/分配上限、越界读写测试；在 Debug 与 ReleaseSafe 下运行。
6. **重生成一致性**：扩展 `tools/regenerate.py`，在临时目录生成 Zig 产物并先通过 `zig build test` 后再替换；`--check` 检测 Zig 产物漂移。
7. **性能基准**：消息级编解码 benchmark，与 Go 版本建立可比较基线；重点观察 RRC 大类型编译时间和二进制体积。

## 6. 分阶段实施

### 阶段 0：语义层与运行时骨架

- 新增 `generator/semantic`，抽取 Go/Zig 共享的纯语义逻辑，保持 Go 产物不变。
- 建立 `runtime/zigruntime` 骨架、错误/诊断/限制类型和 UPER/APER 位级原语。
- 移植底层 runtime 测试，`zig build test` 通过。
- 验收：原始类型编解码与 Go 一致，测试覆盖边界和分配上限。

### 阶段 1：Zig 后端基础类型

- 实现 `-lang zig`、`generator/ziggen`、类型映射、命名、文件组织与 `root.zig`。
- 支持 BOOLEAN / INTEGER / NULL / ENUMERATED / OCTET STRING / BIT STRING / SEQUENCE / CHOICE / SEQUENCE OF / OPTIONAL / DEFAULT / 约束 / 扩展。
- 生成 `validate()`、基础诊断与包级 `encode` / `decode`。
- 验收：简单 ASN.1 模块生成并通过 Zig 测试；与 Go 编码结果逐字节一致。

### 阶段 2：协议语义完整生成

- 对象类、对象集、IE 集合、内联 IE 结构、参数化容器、表约束、open type / CONTAINING、未知扩展保留、typed 常量。
- 9 套协议全部生成并通过编译；在 `-allow-unsupported` 模式下生成与 Go 对齐的 fail-closed 路径。
- 验收：9 套协议 Zig 包生成成功；Go 测试向量可在 Zig 中解码、重编码并保持字节一致。

### 阶段 3：一致性与加固

- 错误上下文、资源限制、`validate()` 语义对齐。
- 差分/模糊测试、重生成一致性检查、benchmark。
- 验收：`zig build test`、跨语言向量测试和重生成检查全部通过。

### 阶段 4：可选增强

- JSON 序列化与 Go JSON 标签语义兼容（方便测试和业务调试）。
- BER 运行时独立 API（如需要）。
- Zig 工具直接读取 AST JSON，减少生成阶段对 Go 的依赖。
- 按编译耗时和体积进一步调整文件粒度。

## 7. 风险与应对

| 风险 | 应对 |
|---|---|
| 两套后端协议语义漂移 | 共享 semantic 层；Go 产物零差异回归；跨语言向量与差分测试 |
| Zig 0.17 标准库 API 变动 | 固定工具链版本；std 调用封装在 runtime 内，集中适配 |
| 大规范生成代码编译慢/体积大 | 每类型独立文件、按需分析；阶段 2 即测 RRC 编译时间和内存 |
| 递归类型与内存所有权复杂 | 生成期 SCC 分析；仅环上使用指针；解码结果采用 arena 包装 |
| unsupported 构造漏网 | 生成阶段默认拒绝；`-allow-unsupported` 显式生成错误路径并输出能力清单 |
| 错误文本与 Go 不一致 | 约定按错误类别和诊断字段对齐，不比较完整字符串 |

## 8. 待确认决策

1. **前端方案**：推荐复用 Go parser/generator 前端生成 Zig 代码；备选是后续用 Zig 读取 AST JSON，第一阶段不做。
2. **内存所有权**：推荐 `decode` 返回内部 arena 的 `Decoded(T)`（`defer deinit()`）；备选是由调用方 allocator 直接拥有并生成递归 `deinit`。
3. **首期范围**：推荐只做 UPER/APER + validate/诊断/限制；BER 和 JSON 放到后续阶段。
4. **Zig 版本**：推荐固定当前环境 `0.17.1`，生成代码以该版本为准。

## 9. 落地状态（实现记录）

已按方案落地以下内容：

- 新增 `runtime/zigruntime/`：纯 Zig 运行时，按 `root.zig` 门面 + `types.zig`、`bit_util.zig`、`encoder.zig`、`decoder.zig`、`list.zig`、`api.zig` 拆分，包含位读写、UPER/APER 原语、SEQUENCE OF 清单、扩展位图、open type/containing 支持、资源上限、`Diagnostic`、`BitString`、`Decoded(T)` arena 所有权模型。
- 新增 `generator/ziggen` 与 `cmd/asn1c -lang zig`：复用现有解析器与 `generator/semantic` 协议语义，生成每类型一个 `.zig` 文件、`root.zig`、`zzz_constants.zig` 与能力清单；Go 后端位于 `generator/gogen`。
- 生成并提交 9 套协议包到 `gen/zig/{rrc_4g,rrc_5g,ngap,s1ap,f1ap,xnap,e1ap,lpp,nrppa}`，`gen/zig/capabilities.json` 与 Go 能力清单一致 fail-closed。
- `build.zig` / `build.zig.zon` 提供 `zig build test`，测试包含运行时原语、诊断、限制，以及从 Go 一致性测试提取的 44 个 NGAP/S1AP/RRC 5G 真实报文向量（解码后重编码逐字节一致，并包含字段、校验、containing raw 透传测试）。
- `tools/regenerate.py` 同时暂存生成 Go/Zig 产物，先在临时工作区运行 `zig build test` 与 `go test` 校验，再原子替换。

实现层面与设计草案的差异说明：

- ENUMERATED 统一使用 `i64` 别名 + 类型前缀常量（与 Go 二进制和常量命名一致），没有生成 Zig `enum`；可扩展枚举的未知扩展值可无损往返，后续可在不改变 wire API 的前提下增强为 `enum`。
- 运行时用 `Encoding` 字段在 UPER/APER 原语内分支，未做编译期 `comptime` 特化；该优化不影响语义和 API，可在性能阶段替换。
- 解码诊断使用 `Encoder`/`Decoder` 上当前路径与上下文记录首次错误，`Diagnostic` 字段包含类型、路径、列表下标、IE ID、criticality、procedureCode、bit 位置和剩余位数，不在错误路径分配或输出载荷。
