from main import greet, add, multiply, subtract

def test_greet():
    assert greet("Alice") == "Hello, Alice!"

def test_add():
    assert add(1, 2) == 3

def test_multiply():
    assert multiply(3, 4) == 12

def test_subtract():
    assert subtract(5, 3) == 2
