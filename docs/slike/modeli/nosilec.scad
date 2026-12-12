$fn=96;
difference(){
  union(){
    cube([120,60,10]);
    translate([0,0,0]) cube([12,60,80]);
    // rebra
    for(y=[0,52]) translate([12,y,10]) rotate([90,0,0]) translate([0,0,-8]) linear_extrude(8) polygon([[0,0],[60,0],[0,60]]);
  }
  for(x=[45,95]) for(y=[18,42]) translate([x,y,-1]) cylinder(d=10,h=12);
  for(y=[18,42]) translate([-1,y,58]) rotate([0,90,0]) cylinder(d=12,h=14);
  translate([70,30,-1]) cylinder(d=6,h=12);
}
