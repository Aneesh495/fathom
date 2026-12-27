// expect: 33
trait Label[A] { def value(): Int }
given intLabel: Label[Int] with {
  def value(): Int = 11
}
given stringLabel: Label[String] with {
  def value(): Int = 22
}
def choose[A](x: A)(using label: Label[A]): Int = label.value()
def main(): Int = choose(42) + choose("hello")
