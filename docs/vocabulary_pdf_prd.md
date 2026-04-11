# PDF 词汇解析与 AI 教学词库生成 PRD

## 1. 文档信息
- 文档名称：PDF 词汇解析与 AI 教学词库生成 PRD
- 版本：V1.0
- 日期：2026-04-10
- 适用项目：`poPoManage`
- 关联技术栈：Go、Vue 3、PostgreSQL、豆包、GLM-4.7

## 2. 背景与目标

当前系统已经具备基础词汇入库和 AI 补全能力，但输入源主要面向词典类文本文件，尚未形成一套完整的“PDF 词汇资料解析 -> 单词标准化 -> AI 生成教学信息 -> 音频生成 -> 词库查询”的闭环。

本期需要建设一个面向教学场景的词汇生产系统。用户上传或导入一个以英文单词为主的 PDF 后，系统需要自动抽取其中的每个单词，并围绕单词生成和保存完整的教学信息，包括但不限于：

- 单词基础信息
- 词性
- 中文意思，且支持一个单词对应多个义项
- 例句
- 单词发音音频
- 例句朗读音频
- 音标
- 词根词缀
- 词形变化
- 近义词、反义词、固定搭配
- 教学备注、记忆技巧、常见错误
- 单词难度

系统后续的核心查询逻辑是“根据单词查询其他信息”，因此词条的唯一性、可检索性、结构化程度、可追溯性优先级高于一次性导入速度。

## 3. 产品目标

### 3.1 业务目标
- 支持从 PDF 中批量生成结构化教学词库。
- 将词库生产过程标准化，减少人工整理成本。
- 支持以后按单词快速查询完整教学信息。
- 为后续练习、背词、教学页面、发音播放等功能提供统一数据底座。

### 3.2 成功标准
- 一个 PDF 导入后，可稳定提取出可用单词列表。
- 单词去重、归一化后可形成唯一词条。
- 每个词条至少具备基础释义、词性、难度、示例句中的核心字段。
- 音频资源可按单词和例句维度挂接与回放。
- 支持失败重试、人工校对和二次补全。

### 3.3 非目标
- 本期不追求完全替代专业词典数据源。
- 本期不要求所有 AI 字段 100% 自动正确，允许人工复核。
- 本期不要求支持所有语言，仅支持英文单词教学场景。

## 4. 目标用户

### 4.1 核心用户
- 教学内容运营人员
- 英语教研人员
- 词库维护人员
- 后续使用词库的学生端 / 教师端业务模块

### 4.2 典型场景
- 运营上传一份词汇 PDF，系统自动生成词条。
- 教研按单词搜索，查看中文义项、例句、音频、词根词缀和难度。
- 运营发现某个词条信息不完整，发起重新 AI 补全或手工修正。
- 前端教学页面根据单词直接拉取完整详情并播放发音。

## 5. 产品范围

### 5.1 本期范围
- PDF 文件导入
- PDF 文本抽取与英文单词识别
- 单词标准化、去重、过滤噪音
- 基于豆包 / GLM-4.7 的词汇教学信息生成
- 单词音频、例句音频生成与存储引用
- 词条结构化入库
- 单词查询接口与详情展示
- 任务状态跟踪、失败重试、人工校对入口
- 自定义难度规则配置与执行

### 5.2 后续范围
- 多 PDF 合并去重
- 与外部权威词典做交叉校验
- 批量人工审核工作台
- 词汇学习计划、记忆曲线、练习题自动生成

## 6. 核心流程

### 6.1 主流程
1. 用户上传 PDF 或选择服务器本地 PDF。
2. 系统创建导入任务，记录文件来源、状态、页数、任务编号。
3. 系统解析 PDF 文本；如文本质量差，则走 OCR 补偿流程。
4. 系统识别候选英文单词并进行清洗。
5. 系统执行单词归一化、去重和无效项过滤。
6. 系统按批次调用 AI 生成词条教学信息。
7. 系统根据配置的 TTS 能力生成单词音频和例句音频。
8. 系统将词条、义项、例句、音频、词根词缀、难度等信息写入数据库。
9. 系统输出任务结果摘要，包括成功数、失败数、重复数、待人工复核数。
10. 前端按单词查询详情，供教学业务使用。

### 6.2 异常流程
- PDF 无法直接提取文本：自动切换 OCR。
- OCR 结果质量低：任务标记为“需人工复核”。
- AI 返回结构异常：自动降批重试，单词级失败进入补偿队列。
- 音频生成失败：不影响词条主体入库，但音频状态需标记为失败并支持补生成。
- 单词重复：不重复建主词条，仅增加来源记录或更新覆盖策略。

## 7. 功能需求

## 7.1 PDF 导入管理

### 功能说明
支持用户上传 PDF 文件，或从指定目录选择 PDF 文件，发起批量词汇导入任务。

### 功能要求
- 支持 `pdf` 格式。
- 支持单文件导入。
- 支持记录文件来源、文件名、大小、页数、导入时间、发起人。
- 支持任务状态：`pending`、`processing`、`partial_success`、`success`、`failed`、`needs_review`。
- 支持展示导入摘要：提取单词数、有效词条数、重复数、AI 失败数、音频失败数。
- 支持任务重试。

## 7.2 PDF 文本解析

### 功能说明
将 PDF 内容转为可用于词条识别的文本。

### 功能要求
- 优先使用可提取文本的 PDF 解析方案。
- 对扫描版 PDF 提供 OCR 兜底。
- 记录页级解析结果和原始文本，便于排障和复核。
- 支持按页保留解析日志和错误信息。

### 规则要求
- 只抽取英文词汇相关内容。
- 过滤纯数字、页码、章节编号、短横线噪音、乱码。
- 支持保留词条原始上下文片段，作为 AI 补全输入参考。

## 7.3 单词识别与标准化

### 功能说明
从 PDF 文本中识别出单词候选项，并完成归一化处理。

### 功能要求
- 支持识别大小写英文单词。
- 支持识别带连字符、撇号的合法词形。
- 支持识别短语，但本期主实体仍以单词为主。
- 输出字段至少包括：
  - 原始文本
  - 标准词元 lemma
  - 标准化检索字段 normalized_lemma
  - 来源页码
  - 来源上下文

### 标准化规则
- 检索统一转小写。
- 去除首尾标点。
- 合并重复空格。
- 同一 PDF 内重复单词只保留一个主记录。
- 可配置停用词过滤，例如过于常见且无需教学的噪音词。

## 7.4 AI 教学信息生成

### 功能说明
对每个单词调用 AI，生成适合教学场景的结构化词汇信息。

### 模型策略
- 豆包 / GLM-4.7 用于语义补全和结构化生成。
- 模型通过统一抽象层接入，支持切换主模型和降级模型。
- 输出必须是严格结构化 JSON。

### 必填生成字段
- lemma
- entry_type
- primary_pos
- phonetic_uk
- phonetic_us
- definition_summary
- senses
- examples
- difficulty_code
- difficulty_label
- difficulty_level

### 建议生成字段
- word_root
- prefix
- suffix
- morphology_note
- usage_note
- memory_tip
- common_error
- relations
- forms
- metadata

### 义项要求
- 一个单词支持多个义项。
- 每个义项至少包含：
  - part_of_speech
  - meaning_zh
  - meaning_en
  - usage_note
  - grammar_pattern
  - sense_order

### 例句要求
- 每个单词支持 1 到 3 条例句。
- 每条例句至少包含：
  - english_sentence
  - chinese_translation
  - example_type
  - example_order
- 例句应尽量简洁、自然、适合教学，不得与单词释义矛盾。

### 生成约束
- 不允许返回与单词不相关的释义。
- 不允许混入 Markdown。
- 对不确定字段允许返回空值，不得强编造。
- 生成结果需要记录模型名称、请求时间、耗时、原始响应摘要。

## 7.5 单词难度规则

### 功能说明
系统需支持自定义难度规则，并将规则结果写入词条。

### 要求
- 难度规则不能写死在 Prompt 中，必须支持配置化。
- 支持至少以下能力：
  - 自定义难度框架名称
  - 自定义难度编码
  - 自定义难度标签
  - 自定义数值等级
  - 根据年级、词频、词长、是否超纲、人工词表等维度判定
- AI 可以给出建议难度，但最终入库结果以系统规则引擎为准。

### 推荐处理顺序
1. 先由 AI 输出候选难度。
2. 再由本地规则引擎做修正或覆盖。
3. 最终保存“AI建议值”和“规则落库值”，便于后续复盘。

## 7.6 音频生成与管理

### 功能说明
为单词和例句生成可播放音频。

### 产品约束
- 豆包和 GLM-4.7 主要承担文本语义生成，不建议直接将音频能力和 LLM 强耦合。
- 音频应通过独立 TTS 抽象层接入，可兼容云端 TTS 或本地 TTS。

### 功能要求
- 支持单词音频。
- 支持例句音频。
- 支持区分英式、美式音频。
- 支持保存音频地址、音频格式、时长、音色、生成状态。
- 支持音频失败后单独补生成，不阻塞词条主体可用。

### 音频生成规则
- 单词音频按词元朗读。
- 例句音频按完整英文句子朗读。
- 同一文本和同一音色生成后应复用，不重复生成。

## 7.7 词库查询

### 功能说明
后续系统主要按单词查询其他信息，因此查询能力是核心输出能力。

### 功能要求
- 支持按单词精确查询。
- 支持按标准化单词查询。
- 支持模糊查询。
- 支持按难度、词性、年级、是否有音频、是否已审核筛选。
- 支持词条详情接口，返回完整教学信息。

### 详情页需展示的信息
- 单词
- 音标
- 词性
- 多个中文义项
- 英文释义
- 例句及中文翻译
- 单词音频
- 例句音频
- 词根词缀
- 词形变化
- 近义词 / 反义词 / 搭配
- 难度等级
- 教学备注
- 来源 PDF
- AI 生成状态和人工审核状态

## 7.8 人工校对与运营能力

### 功能说明
AI 生成内容允许人工复核、修正和重跑。

### 功能要求
- 支持手工编辑词条。
- 支持重跑 AI 补全。
- 支持单独重跑音频生成。
- 支持标记词条状态：`draft`、`ai_generated`、`reviewed`、`published`。
- 支持查看来源 PDF、来源页码、原始上下文、AI 原始结果摘要。

## 8. 数据模型建议

说明：当前项目已存在 `vocabulary_entries`、`vocabulary_senses`、`vocabulary_examples`、`vocabulary_relations`、`vocabulary_forms`。本期建议在复用现有结构的基础上扩展以下模型。

### 8.1 主词条表 `vocabulary_entries`
- `id`
- `lemma`
- `normalized_lemma`
- `entry_type`
- `school_stage`
- `primary_pos`
- `phonetic_uk`
- `phonetic_us`
- `definition_summary`
- `word_root`
- `prefix`
- `suffix`
- `morphology_note`
- `usage_note`
- `memory_tip`
- `common_error`
- `difficulty_framework`
- `difficulty_code`
- `difficulty_label`
- `difficulty_level`
- `curriculum_scope_code`
- `curriculum_scope_label`
- `status`
- `review_status`
- `ai_provider`
- `ai_model`
- `last_analyzed_at`
- `metadata`
- `created_at`
- `updated_at`

### 8.2 义项表 `vocabulary_senses`
- `id`
- `entry_id`
- `part_of_speech`
- `meaning_zh`
- `meaning_en`
- `usage_note`
- `grammar_pattern`
- `sense_order`

### 8.3 例句表 `vocabulary_examples`
- `id`
- `entry_id`
- `sense_id`
- `english_sentence`
- `chinese_translation`
- `example_type`
- `example_order`

### 8.4 关系表 `vocabulary_relations`
- `id`
- `entry_id`
- `relation_type`
- `related_text`
- `normalized_related`
- `note`
- `sort_order`

### 8.5 词形变化表 `vocabulary_forms`
- `id`
- `entry_id`
- `form_type`
- `form_value`
- `description`
- `sort_order`

### 8.6 音频资源表 `vocabulary_audio_assets`
- `id`
- `entry_id`
- `example_id`
- `audio_type`
  - `word_pronunciation`
  - `example_sentence`
- `accent`
  - `uk`
  - `us`
- `voice_name`
- `text_content`
- `storage_url`
- `file_format`
- `duration_ms`
- `provider`
- `status`
  - `pending`
  - `processing`
  - `success`
  - `failed`
- `error_message`
- `created_at`
- `updated_at`

### 8.7 来源表 `vocabulary_sources`
- `id`
- `entry_id`
- `source_type`
  - `pdf`
  - `manual`
  - `import`
- `source_file_name`
- `source_page`
- `source_excerpt`
- `task_id`
- `created_at`

### 8.8 导入任务表 `vocabulary_import_tasks`
- `id`
- `task_no`
- `file_name`
- `file_path`
- `file_hash`
- `page_count`
- `status`
- `total_candidates`
- `valid_entries`
- `duplicate_entries`
- `ai_failed_count`
- `audio_failed_count`
- `started_at`
- `finished_at`
- `error_message`
- `created_by`
- `created_at`

### 8.9 AI 调用日志表 `vocabulary_ai_logs`
- `id`
- `entry_id`
- `task_id`
- `provider`
- `model`
- `prompt_version`
- `request_payload`
- `response_payload`
- `response_status`
- `latency_ms`
- `token_usage`
- `created_at`

### 8.10 难度规则表 `vocabulary_difficulty_rules`
- `id`
- `framework_code`
- `rule_name`
- `rule_version`
- `rule_type`
- `rule_config`
- `priority`
- `enabled`
- `created_at`
- `updated_at`

## 9. 接口建议

### 9.1 导入任务
- `POST /api/vocabulary/pdf-import`
  - 创建 PDF 导入任务
- `GET /api/vocabulary/import-tasks`
  - 查询任务列表
- `GET /api/vocabulary/import-tasks/:id`
  - 查询任务详情
- `POST /api/vocabulary/import-tasks/:id/retry`
  - 重试任务

### 9.2 词条查询
- `GET /api/vocabulary`
  - 列表查询
- `GET /api/vocabulary/:id`
  - 词条详情
- `GET /api/vocabulary/lookup?lemma=...`
  - 按单词查询完整信息

### 9.3 AI / 音频补偿
- `POST /api/vocabulary/:id/enrich`
  - 重跑单词 AI 补全
- `POST /api/vocabulary/:id/audio`
  - 重新生成词条音频
- `POST /api/vocabulary/examples/:id/audio`
  - 重新生成例句音频

### 9.4 运营编辑
- `PATCH /api/vocabulary/:id`
  - 编辑词条基础信息
- `PATCH /api/vocabulary/:id/review-status`
  - 更新审核状态

## 10. AI 与任务架构要求

### 10.1 架构原则
- PDF 解析、AI 补全、音频生成必须是异步任务，避免阻塞 HTTP 请求。
- 任务应支持批次处理和失败重试。
- 每个词条的 AI 结果必须可追踪、可重放、可审计。

### 10.2 推荐任务拆分
1. `pdf_parse_task`
2. `word_extract_task`
3. `word_enrich_task`
4. `audio_generate_task`
5. `quality_check_task`

### 10.3 模型调用策略
- 默认主模型可配置为 `glm-4.7` 或豆包。
- 大批量导入时支持分批处理。
- 返回结构异常时自动缩小批次重试。
- 高价值字段可考虑双模型校验，降低幻觉风险。

## 11. 规则与质检要求

### 11.1 去重规则
- `normalized_lemma + entry_type` 唯一。
- 相同单词来自多个 PDF 时，不重复建主词条，新增来源记录。

### 11.2 内容质检
- 中文义项不能为空。
- 词性必须落在允许枚举中。
- 例句必须包含英文文本。
- 音频文本必须与词条或例句原文一致。
- AI 返回空内容或结构错误时不得直接发布。

### 11.3 审核策略
- AI 成功但未人工审核的数据默认可见性可配置。
- 对高风险字段建议人工抽检：
  - 中文释义
  - 词性
  - 词根词缀
  - 难度等级

## 12. 非功能需求

### 12.1 性能
- 单词查询接口应支持毫秒级响应。
- 大批量 PDF 导入应采用异步队列。

### 12.2 可维护性
- Prompt 版本可管理。
- 模型提供方可切换。
- 难度规则可配置。
- 音频提供方可替换。

### 12.3 可观测性
- 每个任务有状态、耗时、错误信息。
- 每次 AI 调用有日志。
- 每个词条可追溯来源文件和页码。

### 12.4 成本控制
- 相同词条已存在且信息完整时不重复调用 AI。
- 相同文本音频已存在时不重复生成。
- 支持按批次限流和配额控制。

## 13. 风险与应对

### 风险 1：PDF 文本质量差
- 应对：增加 OCR 兜底和人工复核状态。

### 风险 2：AI 幻觉导致词义错误
- 应对：结构化输出、规则校验、抽样审核、必要时双模型校验。

### 风险 3：音频能力来源不稳定
- 应对：抽象独立 TTS 服务，不将音频能力绑定到单一 LLM。

### 风险 4：重复导入造成脏数据
- 应对：文件哈希去重、词条唯一索引、来源表拆分。

### 风险 5：难度定义不断变化
- 应对：难度规则配置化，并保留规则版本号。

## 14. 里程碑建议

### M1：基础可用版
- PDF 上传与任务管理
- PDF 文本抽取
- 单词去重与标准化
- AI 生成基础字段
- 单词查询详情

### M2：教学增强版
- 多义项
- 词根词缀
- 词形变化
- 近反义词与搭配
- 自定义难度规则引擎

### M3：多媒体与运营版
- 单词音频
- 例句音频
- 人工校对工作流
- AI 日志追踪
- 批量补偿任务

## 15. 验收标准

- 上传一个以英文单词为主的 PDF 后，系统能生成结构化词条数据。
- 一个单词可保存多个中文义项和多个例句。
- 可按单词查询词条详情，并返回教学相关完整信息。
- 单词音频和例句音频可独立生成、保存和查询。
- 难度结果由自定义规则落库，不依赖纯模型自由发挥。
- 导入失败、AI 失败、音频失败均有明确状态和补偿机制。

## 16. 实施建议

结合当前仓库现状，建议优先按以下原则落地：

1. 复用现有 `vocabulary_entries / senses / examples / relations / forms` 表，不推翻重做。
2. 新增 `import_tasks`、`sources`、`audio_assets`、`ai_logs`、`difficulty_rules` 五类核心表。
3. 将“AI 补全”和“音频生成”从同步接口拆为异步任务。
4. 将“AI 建议难度”和“规则最终难度”分开存储，避免后续规则迭代时无法追溯。
5. 将“按单词查询详情”作为第一优先级接口，因为它是后续所有教学场景的核心消费入口。

