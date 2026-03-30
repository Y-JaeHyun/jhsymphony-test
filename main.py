def greet(name: str) -> str:
    return f"Hello, {name}!"

def add(a: int, b: int) -> int:
    return a + b

def square(n: int) -> int:
    return n * n

if __name__ == "__main__":
    print(greet("World"))
    print(add(1, 2))
    print(square(3))
