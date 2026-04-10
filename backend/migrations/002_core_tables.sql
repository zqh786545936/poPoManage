-- 002_core_tables.sql

-- 试卷表 (exam_papers)
CREATE TABLE IF NOT EXISTS exam_papers (
    id SERIAL PRIMARY KEY,
    original_file_name VARCHAR(255) NOT NULL UNIQUE, -- 防止重复解析
    parsed_display_name VARCHAR(255),
    region_code VARCHAR(10),
    region_name VARCHAR(50),
    exam_year INTEGER,
    status VARCHAR(20) DEFAULT 'pending',
    parsed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 题目表 (exam_questions)
CREATE TABLE IF NOT EXISTS exam_questions (
    id SERIAL PRIMARY KEY,
    paper_id INT REFERENCES exam_papers(id) ON DELETE CASCADE,
    question_type_code VARCHAR(20) NOT NULL,
    question_stem TEXT NOT NULL,
    options JSONB,
    correct_answer VARCHAR(50) NOT NULL,
    knowledge_points TEXT[],
    core_words TEXT[],
    solution_thought TEXT,
    error_analysis JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 创建索引以优化查询
CREATE INDEX IF NOT EXISTS idx_exam_papers_status ON exam_papers(status);
CREATE INDEX IF NOT EXISTS idx_exam_questions_paper_id ON exam_questions(paper_id);
CREATE INDEX IF NOT EXISTS idx_exam_questions_type_code ON exam_questions(question_type_code);

-- 针对数组字段的 GIN 索引 (要求：为 core_words 字段建立 GIN 索引以支持高效模糊查询)
CREATE INDEX IF NOT EXISTS idx_exam_questions_core_words ON exam_questions USING GIN (core_words);
