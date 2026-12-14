-- Database schema for the Secure Task Management API.
-- Run this file once in phpMyAdmin (SQL tab). It is safe to run again.

CREATE DATABASE IF NOT EXISTS secure_task_management;
USE secure_task_management;

-- Users: passwords are stored only as bcrypt hashes.
-- role is "user" for normal accounts and "admin" for administrators.
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    name          VARCHAR(100)  NOT NULL,
    email         VARCHAR(255)  NOT NULL UNIQUE,
    password_hash VARCHAR(255)  NOT NULL,
    role          VARCHAR(20)   NOT NULL DEFAULT 'user',
    created_at    DATETIME      NOT NULL
);

-- Tasks: each task belongs to the user in created_by.
-- Deleting a user also deletes that user's tasks.
CREATE TABLE IF NOT EXISTS tasks (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    title       VARCHAR(200)  NOT NULL,
    description TEXT          NOT NULL,
    status      VARCHAR(20)   NOT NULL,
    created_by  BIGINT        NOT NULL,
    created_at  DATETIME      NOT NULL,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
);
