"""Habits and completions in a local SQLite database."""

import sqlite3
from datetime import date
from typing import NamedTuple

SCHEMA = """
CREATE TABLE IF NOT EXISTS habit (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    usual_time TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS completion (
    habit INTEGER NOT NULL REFERENCES habit (id),
    day TEXT NOT NULL,
    PRIMARY KEY (habit, day)
);
"""


class Habit(NamedTuple):
    id: int
    name: str
    usual_time: str


class Store:
    def __init__(self, path: str = "habits.db") -> None:
        self.db = sqlite3.connect(path)
        self.db.executescript(SCHEMA)

    def add_habit(self, name: str, usual_time: str) -> Habit:
        cursor = self.db.execute(
            "INSERT INTO habit (name, usual_time) VALUES (?, ?)", (name, usual_time)
        )
        self.db.commit()
        return Habit(cursor.lastrowid, name, usual_time)

    def habits_at(self, usual_time: str) -> list[Habit]:
        rows = self.db.execute(
            "SELECT id, name, usual_time FROM habit WHERE usual_time = ?", (usual_time,)
        )
        return [Habit(*row) for row in rows]

    def add_completion(self, habit: Habit, day: date) -> None:
        self.db.execute(
            "INSERT OR IGNORE INTO completion (habit, day) VALUES (?, ?)",
            (habit.id, day.isoformat()),
        )
        self.db.commit()

    def is_done(self, habit: Habit, day: date) -> bool:
        row = self.db.execute(
            "SELECT 1 FROM completion WHERE habit = ? AND day = ?",
            (habit.id, day.isoformat()),
        ).fetchone()
        return row is not None
