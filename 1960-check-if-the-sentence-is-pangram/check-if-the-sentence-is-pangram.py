class Solution:
    def checkIfPangram(self, sentence: str) -> bool:
        
        eng = set()
        for i in range(26):
            eng.add(chr(ord("a") + i))
        
        for ch in eng:
            if ch not in set(sentence):
                return False

        return True
        
            