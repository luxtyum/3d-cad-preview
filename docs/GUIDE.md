<div align="center">

<img src="slike/ikona.png" width="80" alt="3D CAD Preview">

# 3D CAD Preview – user guide

*[Slovenščina](NAVODILA.md)* · [Back to README](../README.md)

</div>

All pictures in this guide are made by the program itself from the models in
[`slike/modeli`](slike/modeli) (script [`slike/izdelaj.sh`](slike/izdelaj.sh)).

- [1. Turn on the preview](#1-turn-on-the-preview)
- [2. 3D models: the smallest stock](#2-3d-models-the-smallest-stock)
- [3. Stock on a clicked face](#3-stock-on-a-clicked-face)
- [4. Drawings: measuring](#4-drawings-measuring)
- [5. Drawings: selecting contours](#5-drawings-selecting-contours)
- [6. Open contours](#6-open-contours)
- [7. Filling closed loops](#7-filling-closed-loops)
- [8. Buttons at a glance](#8-buttons-at-a-glance)

## 1. Turn on the preview

1. Install 3D CAD Preview (no administrator rights needed).
2. In File Explorer choose **View → Preview pane** (or press `Alt+P`).
3. Select a CAD file. The model appears in the pane on the right; thumbnails appear in all
   icon views.

The buttons at the top of the pane change the view; your choices (theme, edges, stock,
allowance, units …) are remembered for the next file.

## 2. 3D models: the smallest stock

Every 3D model is shown with the **smallest stock** it fits in, drawn in gold with its
dimensions. The line at the bottom gives the stock size with the allowance, and the second
shape for comparison (box ↔ cylinder).

<img src="slike/en/nosilec.png" alt="Bracket with box stock">

- **Box / Cylinder** – switch the stock shape.
- **– Allowance 2 mm +** – allowance per side, added to every dimension.
- **Smallest / Along axes** – appears only when an oblique stock is smaller than the
  axis-aligned one; switches between the smallest (possibly oblique) and the axis-aligned stock.
- **Axis** – for a cylinder: which axis the cylinder runs along.
- **Edges**, **Light/Dark**, **mm/in** – edges on or off, theme, units.
- Drag to rotate, right button to pan, wheel to zoom, double-click to reset the view.

<img src="slike/en/znak.png" alt="Coloured 3MF model with the smallest oblique cylinder">

*A coloured 3MF model: the smallest stock is a cylinder at an angle to the axes.*

## 3. Stock on a clicked face

Parts are usually machined lying on a flat face. **Click a flat face** and the stock is
turned so that it lies on that face; the face is highlighted and the button **On face**
appears. Click **On face** again, or click beside the model, to go back to the smallest stock.

<img src="slike/en/ploskev.png" alt="Stock placed on the clicked face">

## 4. Drawings: measuring

In DXF and DWG drawings **click a line, arc or circle**. The panel shows its length,
radius and diameter, angle, centre, the contour it belongs to (perimeter and area) and its
layer.

<img src="slike/en/mera.png" alt="Measuring a circle">

The bottom lines always show the whole drawing: stock plate (or circle), total cut length,
number of contours, holes by diameter, area and steel weight per millimetre of thickness.

## 5. Drawings: selecting contours

When a drawing has several parts, select only the ones you need:

- **Ctrl+click** a contour to add or remove it,
- **Ctrl+drag** a window around contours,
- or press **Select more** and click without Ctrl.

Selected contours are green and the stock, cut length and area are given **for the
selection only**. **Clear selection** starts again.

<img src="slike/en/izbor.png" alt="Two selected contours with their stock">

## 6. Open contours

A laser or CNC cutter needs closed contours. 3D CAD Preview finds contours that **almost
close** and marks both loose ends with **red circles**; the warning line says how many there
are.

<img src="slike/en/odprta.png" alt="Open contours marked with red circles">

Click a line of such a contour: the panel says **“Contour is not closed”** and gives its
length. Zoom in with the wheel to see the gap:

<img src="slike/en/vrzel.png" alt="Close-up of the gap in a contour">

The **Open contours** button (shown only when there are any) hides or shows the marks (for example, for drawings where open
lines are intentional, like centre lines).

## 7. Filling closed loops

**Fill Closed Loops** fills every closed contour by the even-odd rule, so holes stay empty.
It is the quickest way to see which parts of a drawing are really cut-ready.

<img src="slike/en/prirobnica.png" alt="Flange with filled closed loops">

## 8. Buttons at a glance

| Button | 3D | Drawing |
|---|---|---|
| Isometric, Front, Top, Right | standard views | – |
| Fit | – | fit the drawing |
| Edges | show edges | – |
| Stock | show the stock | show the stock |
| Box / Cylinder, Plate / Circle | stock shape | stock shape |
| Smallest / Along axes | oblique or axis-aligned stock | – |
| Axis | cylinder axis | – |
| On face | stock on the clicked face | – |
| Select more, Clear selection | – | contour selection |
| Open contours | – | show the red marks |
| Fill Closed Loops | – | fill closed contours |
| – Allowance + | allowance per side | allowance per side |
| mm / in | units | units |
| Light / Dark | theme | theme |
