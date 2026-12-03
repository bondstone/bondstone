"""Habits: create them and log when they are done."""

from datetime import date


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time, colour="grey"):
    habit = {"name": name, "usual_time": usual_time, "colour": colour, "done": []}
    store.append(habit)
    return habit


# bondstone: REQ-HAB-002
def log_completion(habit, day=None):
    habit["done"].append(day or date.today())
