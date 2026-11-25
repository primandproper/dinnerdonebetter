The saga's third step, `initializeGroceryList` in `saga.go`, has the same skeleton as the second: re-read the plan, return early if `GroceryListInitialized` is set, generate, write items and flag in one transaction, record the created IDs for compensation. What differs is the generator, shown here.

`GenerateGroceryListInputs` takes the whole hydrated plan and walks only options with `Chosen` set. For each chosen option, each meal component, and each recipe (plus its associated recipes), every step ingredient becomes a quantity:

- Scale is `MealScale` times the component's `RecipeScale` times the ingredient's own `ScaleFactor`.
- Ingredients that are another step's product are skipped, since nobody buys them. So is anything in `groceryListExcludedIngredientSlugs`, which today is water.
- Quantities for the same ingredient in the same measurement unit are merged across the plan into one line. When a merged line draws on more than one option, recipe or step, those attribution fields are nulled so the line does not claim a single source.

The highlighted block is where **recipe option selections** take effect. Several ingredients sharing one `Index` in a step form an option group (butter or margarine). For a group, the creator looks up a selection keyed by step, index and type. With a selection, only the ingredient whose `OptionIndex` matches is bought; without one, `OptionIndex` 0 is. The docs give the rationale: the first option is the primary one, and a list should never show both alternatives.

Only selections of type `ingredient` are read here. Instrument and vessel selections are stored and have no effect on the list.

The timing matters for a member. Selections are read once, when this step runs. One changed after the list exists changes nothing, because the flag stops the step from running again and nothing regenerates a list.

Items are written with status `needs`, and each creation emits its own event. From then on the list belongs to the household: members edit, add and archive items through the manager, and the saga's compensation would delete only the IDs it recorded creating.
