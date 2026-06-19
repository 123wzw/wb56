# 嵌套 if-else 和 for 循环测试用例
def test_nested():
    result = []
    
    for i in range(5):
        if i % 2 == 0:
            for j in range(3):
                if j < 2:
                    result.append(f"even-{i}-{j}")
                else:
                    result.append(f"even-{i}-else")
        else:
            if i > 2:
                for k in range(2):
                    result.append(f"odd-large-{i}-{k}")
            elif i == 1:
                result.append("odd-one")
            else:
                result.append("odd-other")
    
    return result

# 装饰器测试
@decorator_one
@decorator_two
def decorated_func(x, y):
    return x + y
