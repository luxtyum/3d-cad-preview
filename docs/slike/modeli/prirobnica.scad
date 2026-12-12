$fn=120;
difference(){
  circle(d=160);
  circle(d=70);
  for(a=[0:45:315]) rotate(a) translate([62,0]) circle(d=14);
  for(a=[22.5:90:360]) rotate(a) translate([45,0]) circle(d=6);
}
