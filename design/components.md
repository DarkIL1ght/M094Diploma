# Базовые компоненты (A-04)

Библиотека компонентов находится в Figma, на странице **Components**:
https://www.figma.com/design/eEmIWFxA3osoTxvca04MNs/Diploma

Все цвета, отступы, радиусы и размеры шрифта привязаны к переменным из `design/tokens.json` (задача A-03).

## Компоненты

| Компонент | Варианты | Свойства |
|---|---|---|
| Button | Style: Primary, Secondary, Ghost, Danger; Size: Small, Medium; State: Default, Hover, Disabled (24) | Label |
| Input | State: Default, Focus, Error, Disabled (4) | Label, Placeholder, Helper, Show helper |
| Tab | State: Default, Hover, Active, Disabled (4) | Label |
| Tabs | панель из экземпляров Tab | — |
| Badge | Tone: Neutral, Info, Success, Warning, Error и 8 акцентов (13) | Label |
| Toast | Type: Info, Success, Warning, Error (4) | Title, Message |
| Modal | Type: Default, Destructive (2); кнопки футера — экземпляры Button | Title, Body |
| Skeleton | Shape: Text, Title, Avatar, Image, Button (5) | — |

Всего: 7 семейств компонентов, 57 вариантов.

## Текстовые стили

Шрифт Inter. Размер шрифта в стилях привязан к переменным `font/size/*` из `design/tokens.json`.

| Стиль | Размер, начертание |
|---|---|
| Text/Micro | 11, Regular |
| Text/Caption | 12, Regular |
| Text/Label Small | 12, Medium |
| Text/Body Small | 13, Regular |
| Text/Label Compact | 13, Medium |
| Text/Body | 14, Regular |
| Text/Label | 14, Medium |
| Text/Body Large | 16, Regular |
| Text/Label Large | 16, Medium |
| Text/Subtitle | 16, Semi Bold |
| Text/Title | 18, Semi Bold |
| Text/Heading | 20, Semi Bold |
| Text/Heading Large | 24, Semi Bold |
| Text/Display | 28, Semi Bold |

Стиль `Text/Code` (код) описан в `design/learning-components.md`. Редкие сочетания, не вошедшие в шкалу, заведены как `Text/<размер> <начертание>`: 11 Semi Bold, 12 Semi Bold, 13 Semi Bold, 14 Semi Bold, 15 Medium, 18 Regular, 18 Medium, 24 Regular. Это следы ручной подгонки вайрфреймов: при желании их можно привести к основной шкале.

## Где используется

Кнопки и бейджи заменены экземплярами компонентов на экранах вайрфреймов (разделы H, L, T, P, I, K, M, N, O, X, мобильные и меню).

## Ограничения

- У Skeleton нет анимации мерцания (в Figma через API её не задать).
- Тёмной темы нет: на тарифе Starter доступен один режим переменных.
- Тень у Toast и Modal задана вручную, а не токеном.
- Не заменены на компоненты: калькулятор, кнопки-иконки, шаги онбординга, чипы ТГО, вкладки профиля, кнопка «Сбросить прогресс».
