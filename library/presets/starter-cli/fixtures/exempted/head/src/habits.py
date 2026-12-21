"""Habits: create, log, archive and share them."""

from datetime import datetime


# bondstone: REQ-HAB-001
def create_habit(habits, name, usual_time):
    habit = {"name": name, "usual_time": usual_time, "done": set(), "archived": False}
    habits.append(habit)
    return habit


# bondstone: REQ-HAB-002
def log_completion(habit, now=None):
    habit["done"].add((now or datetime.now()).date())
