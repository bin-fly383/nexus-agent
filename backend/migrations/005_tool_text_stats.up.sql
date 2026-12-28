INSERT INTO tools (code, name, type, description, parameters, handler, timeout_ms, is_dangerous)
VALUES ('text_stats', '文本统计', 'builtin',
 '统计一段文本的字符数（按 Unicode 字符）、词数（空格分词）与行数',
 '{"type":"object","properties":{"text":{"type":"string","description":"要统计的文本"}},"required":["text"]}',
 'text_stats', 3000, FALSE)
ON CONFLICT (code) DO NOTHING;