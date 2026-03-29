def greet(name: str) -> str:
    return f"Hello, {name}!"

def add(a: int, b: int) -> int:
    if not isinstance(a, (int, float)) or not isinstance(b, (int, float)):
        raise TypeError(f"add() requires numeric arguments, got {type(a).__name__} and {type(b).__name__}")
    return a + b

if __name__ == "__main__":
    print(greet("World"))
    print(add(1, 2))
