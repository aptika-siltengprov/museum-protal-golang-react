# Museum Portal

The public portal and internal management system for the museum's collections, exhibitions, events, and editorial content.

## Language

**Collection**:
A curated grouping of **Artifacts** organized by theme, era, origin, or provenance.
_Avoid_: Category, folder, archive

**Artifact**:
An individual physical or digital museum object belonging to one or more **Collections**.
_Avoid_: Item, asset, exhibit (use **Exhibition** for curated displays)

**Exhibition**:
A curated display of **Artifacts**, either permanent or scheduled for a date range.
_Avoid_: Show, gallery, showcase

**Article**:
An editorial post published by the museum, such as news, research notes, or announcements.
_Avoid_: Post, blog, story

**Event**:
A scheduled museum activity for visitors, such as a lecture, workshop, or guided tour.
_Avoid_: Program, activity, session

**Staff Member**:
An authenticated museum employee or contributor with access to internal management features, governed by one or more **Roles**.
_Avoid_: User, account, admin (use **Role** for permissions)

**Role**:
A named set of permissions assigned to a **Staff Member** under RBAC (for example, curator, editor, administrator).
_Avoid_: Group, tier, level
