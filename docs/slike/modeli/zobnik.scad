$fn=64;
z=24; m=3; r=z*m/2;
difference(){
  union(){
    linear_extrude(20) union(){
      circle(r=r-1.25*m);
      for(i=[0:z-1]) rotate(i*360/z) polygon([[r-1.25*m-0.5,-2.4],[r+m,-1.1],[r+m,1.1],[r-1.25*m-0.5,2.4]]); // zob sega v telo
    }
    translate([0,0,19.5]) cylinder(d=30,h=12.5); // prekrivanje, sicer OpenSCAD 2021 izgubi telo
  }
  translate([0,0,-1]) cylinder(d=14,h=40);
  translate([-2.5,5,-1]) cube([5,4.5,40]);
  for(a=[0:60:300]) rotate(a) translate([22,0,-1]) cylinder(d=9,h=22);
}
