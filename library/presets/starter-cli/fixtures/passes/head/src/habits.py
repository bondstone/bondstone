"""Habits: create, log, archive and share them."""

from datetime import datetime


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time):
    if not name.strip():
        raise ValueError("a habit needs a name")
    habit = {"name": name.strip(), "usual_time": usual_time, "done": set(), "archived": False}
    store.append(habit)
    return habit


# bondstone: REQ-HAB-002
def log_completion(habit, now=None):
    habit["done"].add((now or datetime.now()).date())
