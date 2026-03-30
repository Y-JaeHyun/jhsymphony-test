from main import greet, add, square

def test_greet():
    assert greet("Alice") == "Hello, Alice!"

def test_add():
    assert add(1, 2) == 3

def test_square():
    assert square(4) == 16
    assert square(-3) == 9
    assert square(0) == 0
