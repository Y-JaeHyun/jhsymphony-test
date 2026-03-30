import math


def greet(name: str) -> str:
    return f"Hello, {name}!"


def add(a: int, b: int) -> int:
    return a + b


def sqrt(number: float) -> float:
    if number < 0:
        raise ValueError("Cannot calculate square root of a negative number.")
    return math.sqrt(number)


if __name__ == "__main__":
    print(greet("World"))
    print(add(1, 2))
    print(sqrt(4))
