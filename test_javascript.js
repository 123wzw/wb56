// This is a single-line comment
/*
 * This is a multi-line comment
 * also known as a block comment
 */

import { useState, useEffect } from 'react';

const PI = 3.14159;

const add = (a, b) => a + b;

const multiply = (a, b) => {
    const result = a * b;
    return result;
};

const greet = (name = 'World') => `Hello, ${name}!`;

class Person {
    constructor(name, age) {
        this.name = name;
        this.age = age;
    }
    
    sayHello() {
        console.log(`Hello, I'm ${this.name}`);
    }
    
    static create(name, age) {
        return new Person(name, age);
    }
    
    get info() {
        return `${this.name}, ${this.age} years old`;
    }
}

const { name, age } = person;
const [count, setCount] = useState(0);

const items = [1, 2, 3];
const moreItems = [...items, 4, 5, 6];

const obj = {
    name: 'test',
    value: 42,
    nested: {
        a: 1,
        b: 2
    }
};

async function fetchData(url) {
    try {
        const response = await fetch(url);
        const data = await response.json();
        return data;
    } catch (error) {
        console.error('Error:', error);
        throw error;
    } finally {
        console.log('Fetch complete');
    }
}

function* fibonacci(n) {
    let a = 0, b = 1;
    for (let i = 0; i < n; i++) {
        yield a;
        [a, b] = [b, a + b];
    }
}

const sum = numbers.reduce((acc, x) => acc + x, 0);

export { add, multiply, Person, fetchData };
export default add;
