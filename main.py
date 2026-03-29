def greet(name: str) -> str:
    return f"Hello, {name}!"

def add(a: int, b: int) -> int:
    return a + b

def divide(a: int, b: int) -> float:
    if b == 0:
        raise ValueError("division by zero")
    return a / b

if __name__ == "__main__":
    print(greet("World"))
    print(add(1, 2))
