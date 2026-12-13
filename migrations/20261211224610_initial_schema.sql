-- Create "categories" table
CREATE TABLE `categories` (
  `id` integer NULL,
  `name` text NOT NULL,
  `description` text NOT NULL,
  PRIMARY KEY (`id`)
);
-- Create "question_completions" table
CREATE TABLE `question_completions` (
  `id` integer NULL,
  `question_id` text NOT NULL,
  `session_id` integer NOT NULL,
  `completed_at` timestamp NOT NULL DEFAULT (CURRENT_TIMESTAMP),
  `completed` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `0` FOREIGN KEY (`session_id`) REFERENCES `sessions` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT `1` FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION,
  CHECK (completed IN (0, 1))
);
-- Create "questions" table
CREATE TABLE `questions` (
  `id` text NOT NULL,
  `title` text NOT NULL,
  `difficulty` text NOT NULL,
  `description` text NOT NULL,
  `tags` text NOT NULL DEFAULT '[]',
  `url` text NOT NULL,
  `estimated_minutes` integer NOT NULL,
  `category_id` integer NOT NULL,
  `topic_id` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `0` FOREIGN KEY (`topic_id`) REFERENCES `topics` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT `1` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION,
  CHECK (json_valid(tags) AND json_type(tags) = 'array')
);
-- Create "session_questions" table
CREATE TABLE `session_questions` (
  `session_id` integer NOT NULL,
  `question_id` text NOT NULL,
  PRIMARY KEY (`session_id`, `question_id`),
  CONSTRAINT `0` FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT `1` FOREIGN KEY (`session_id`) REFERENCES `sessions` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "session_questions_question_id_idx" to table: "session_questions"
CREATE INDEX `session_questions_question_id_idx` ON `session_questions` (`question_id`);
-- Create "sessions" table
CREATE TABLE `sessions` (
  `id` integer NULL,
  `created_at` timestamp NOT NULL DEFAULT (CURRENT_TIMESTAMP),
  `finished_at` timestamp NULL,
  `completed` integer NOT NULL,
  PRIMARY KEY (`id`),
  CHECK (completed IN (0, 1))
);
-- Create "topics" table
CREATE TABLE `topics` (
  `id` integer NULL,
  `name` text NOT NULL,
  `description` text NOT NULL,
  PRIMARY KEY (`id`)
);
