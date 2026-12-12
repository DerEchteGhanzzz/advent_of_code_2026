import numpy as np
import sympy
lines: list[str] = []
with open("./day7/input.txt", 'r') as f:
    lines = [l.strip() for l in f.readlines()]
lines = [l for l in lines if l != ""]

lines_between = [l for l in lines if " is between " in l]
lines_from = [l for l in lines if " from " in l]
lines_at = [l for l in lines if " at " in l]

coordinate_ans = []
for coordinate_idx in range(2):
    
    variables = []
    vars_had = {}
    equations: list[list[int]] = []
    rhs = []
    done = True
    
    for line in lines_at:
        v, coords = line.split(' is at ')

        coord = int(coords.split(',')[coordinate_idx])
        
        if v not in vars_had:
            vars_had[v] = len(variables)
            variables.append(v)
        idx1 = vars_had[v]
        equation = [0 for _ in range(len(variables))]
        equation[idx1] = 1
        equations.append(equation)
        rhs.append(coord)

    for line in lines_from:
        v, rest = line.split(' is ')
        coords, v1 = rest.split(' from ')
        coord = int(coords.split(',')[coordinate_idx])

        if v not in vars_had:
            vars_had[v] = len(variables)
            variables.append(v)

        if v1 not in vars_had:
            vars_had[v1] = len(variables)
            variables.append(v1)
        
        idx1, idx2 = vars_had[v], vars_had[v1]
        equation = [0 for _ in range(len(variables))]
        equation[idx1] = 1
        equation[idx2] = -1
        equations.append(equation)
        rhs.append(coord)

    for line in lines_between:
        v, vs = line.split(' is between ')

        v1, v2 = vs.split(' and ')

        vs_sort = sorted([v1, v2])
        v1 = vs_sort[0]
        v2 = vs_sort[1]

        if v not in vars_had:
            vars_had[v] = len(variables)
            variables.append(v)
        if v1 not in vars_had:
            vars_had[v1] = len(variables)
            variables.append(v1)
        if v2 not in vars_had:
            vars_had[v2] = len(variables)
            variables.append(v2)
        
        idx1, idx2, idx3 = vars_had[v], vars_had[v1], vars_had[v2]
        equation = [0 for _ in range(len(variables))]
        equation[idx1] = -1
        equation[idx2] = 0.5
        equation[idx3] = 0.5
        equations.append(equation)
        rhs.append(0)


    num_eq = len(equations)
    for idx in range(num_eq):
        e = equations[idx]
        while len(e) < len(variables):
            e.append(0)
    
    x = sympy.symbols(f"x0:{len(variables)}")
    A = sympy.Matrix(equations)
    B = sympy.Matrix(rhs)
    
    big_x_idx = vars_had['X']
    sol = sympy.linsolve((A, B), x)

    coordinate_ans.append(list(sol)[0][big_x_idx])
print(f"{int(coordinate_ans[0])},{int(coordinate_ans[1])}")