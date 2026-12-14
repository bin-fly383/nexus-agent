-- 长期记忆增量抽取检查点：记录本会话已抽取到哪条消息。
-- pump 每积累 N 条新消息触发一次，只抽检查点之后的增量，避免重复抽取。
ALTER TABLE sessions
    ADD COLUMN last_memory_extract_msg_id BIGINT NOT NULL DEFAULT 0;
