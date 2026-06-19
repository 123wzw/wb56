// 嵌套 if-else 和 for 循环测试用例
function testNested() {
    const result = [];
    
    for (let i = 0; i < 5; i++) {
        if (i % 2 === 0) {
            for (let j = 0; j < 3; j++) {
                if (j < 2) {
                    result.push(`even-${i}-${j}`);
                } else {
                    result.push(`even-${i}-else`);
                }
            }
        } else {
            if (i > 2) {
                for (let k = 0; k < 2; k++) {
                    result.push(`odd-large-${i}-${k}`);
                }
            } else if (i === 1) {
                result.push("odd-one");
            } else {
                result.push("odd-other");
            }
        }
    }
    
    return result;
}

// 类和 getter/setter 测试
class Example {
    constructor(value) {
        this._value = value;
    }
    
    get value() {
        return this._value;
    }
    
    set value(v) {
        this._value = v;
    }
    
    static create(v) {
        return new Example(v);
    }
    
    *generator() {
        yield this._value;
    }
}
