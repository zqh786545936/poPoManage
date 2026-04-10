-- 001_init.sql
-- Initialize database tables for exam-assistant-backend

-- 扩展 UUID 生成模块
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 试卷表 (papers)
CREATE TABLE IF NOT EXISTS papers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    original_file_name VARCHAR(255) NOT NULL,    -- 原始文件名保留
    parsed_display_name VARCHAR(255) NOT NULL,   -- 解析后的标准化名称
    region_code VARCHAR(10),                     -- 地区编码 (如 GB/T 2260 六位行政区划代码)
    region_name VARCHAR(50),                     -- 地区名称 (仅用于展示)
    grade VARCHAR(20),                           -- 年级 (如: 七年级, 八年级)
    term VARCHAR(20),                            -- 学期 (如: 上学期, 下学期)
    subject VARCHAR(50) NOT NULL DEFAULT '英语', -- 学科 (默认为英语)
    year INT,                                    -- 年份 (如: 2024)
    status VARCHAR(20) DEFAULT 'pending',        -- 试卷状态 (pending, parsing, completed, failed)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 题目表 (questions)
CREATE TABLE IF NOT EXISTS questions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
    question_num INT,                            -- 题号 (在试卷中的顺序号)
    type_code VARCHAR(50) NOT NULL,              -- 题型编码 (如: SINGLE_CHOICE, FILL_IN_BLANK)
    content TEXT NOT NULL,                       -- 题目正文内容
    options JSONB,                               -- 选项 (选择题使用 JSONB 存储数组或对象)
    answer TEXT,                                 -- 标准答案
    analysis TEXT,                               -- 解析说明
    knowledge_points TEXT[],                     -- 考点列表 (使用 PostgreSQL 数组类型)
    word_list TEXT[],                            -- 单词列表 (使用 PostgreSQL 数组类型)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引以优化查询
CREATE INDEX IF NOT EXISTS idx_papers_region_code ON papers(region_code);
CREATE INDEX IF NOT EXISTS idx_papers_status ON papers(status);
CREATE INDEX IF NOT EXISTS idx_questions_paper_id ON questions(paper_id);
CREATE INDEX IF NOT EXISTS idx_questions_type_code ON questions(type_code);

-- 针对数组字段的 GIN 索引 (如果需要按单词或考点查询)
CREATE INDEX IF NOT EXISTS idx_questions_word_list ON questions USING GIN (word_list);
CREATE INDEX IF NOT EXISTS idx_questions_knowledge_points ON questions USING GIN (knowledge_points);
